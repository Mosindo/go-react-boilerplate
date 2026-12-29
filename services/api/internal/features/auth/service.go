package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/mail"
	"strings"
	"sync"
	"time"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	accessTokenTTL       = 15 * time.Minute
	refreshTokenTTL      = 30 * 24 * time.Hour
	resetCodeTTL         = 15 * time.Minute
	resetCodeMinInterval = time.Minute
	resetCodeMaxAttempts = 5
	mailTimeout          = 30 * time.Second
	minPasswordLength    = 8
	maxPasswordBytes     = 72 // bcrypt hard limit
)

var (
	ErrEmailExists         = apperr.Conflict("email_taken", "an account already exists for this email")
	ErrEmailBanned         = apperr.Forbidden("email_banned", "this email can no longer be used to sign up")
	ErrInvalidCredentials  = apperr.Unauthorized("invalid_credentials", "invalid email or password")
	ErrInvalidRefreshToken = apperr.Unauthorized("invalid_refresh_token", "session expired, please sign in again")
	ErrUserNotFound        = apperr.Unauthorized("user_not_found", "account not found")
	ErrInvalidEmail        = apperr.Validation("invalid_email", "please enter a valid email address")
	ErrWeakPassword        = apperr.Validation("weak_password", "password must be 8 to 72 characters and contain a letter and a digit")
	ErrInvalidResetCode    = apperr.Validation("invalid_reset_code", "the code is invalid or has expired")
	ErrWrongPassword       = apperr.Forbidden("wrong_password", "password is incorrect")
	ErrSamePassword        = apperr.Validation("same_password", "the new password must be different from the current one")
)

// dummyHash is compared against when an email is unknown so that login
// timing does not reveal which emails are registered.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("timing-equalizer-password"), bcrypt.DefaultCost)

// Realtime is the subset of the realtime hub used by auth.
type Realtime interface {
	realtime.Publisher
	Disconnect(userID string)
	DisconnectSession(userID, sessionID string)
	DisconnectOtherSessions(userID, keepSessionID string)
}

type Service struct {
	repo      Repository
	jwtSecret []byte
	mailer    mailer.Mailer
	storage   storage.Storage
	realtime  Realtime
	mails     sync.WaitGroup // emails being delivered in the background
}

func NewService(repo Repository, jwtSecret []byte, m mailer.Mailer, s storage.Storage, rt Realtime) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret, mailer: m, storage: s, realtime: rt}
}

func (s *Service) Register(ctx context.Context, email, password, userAgent, ipAddress string) (Tokens, Me, error) {
	normalizedEmail, err := NormalizeEmail(email)
	if err != nil {
		return Tokens{}, Me{}, err
	}
	if err := ValidatePassword(password); err != nil {
		return Tokens{}, Me{}, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return Tokens{}, Me{}, err
	}
	user, err := s.repo.CreateUser(ctx, normalizedEmail, string(hash))
	if err != nil {
		if errors.Is(err, errRepoEmailExists) {
			return Tokens{}, Me{}, ErrEmailExists
		}
		if errors.Is(err, errRepoEmailBanned) {
			return Tokens{}, Me{}, ErrEmailBanned
		}
		return Tokens{}, Me{}, err
	}

	tokens, err := s.issueSessionTokens(ctx, user.ID, userAgent, ipAddress)
	if err != nil {
		return Tokens{}, Me{}, err
	}
	return tokens, Me{User: user}, nil
}

func (s *Service) Login(ctx context.Context, email, password, userAgent, ipAddress string) (Tokens, Me, error) {
	normalizedEmail, err := NormalizeEmail(email)
	if err != nil {
		return Tokens{}, Me{}, ErrInvalidCredentials
	}
	stored, err := s.repo.GetUserAuthByEmail(ctx, normalizedEmail)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
			return Tokens{}, Me{}, ErrInvalidCredentials
		}
		return Tokens{}, Me{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)); err != nil {
		return Tokens{}, Me{}, ErrInvalidCredentials
	}

	tokens, err := s.issueSessionTokens(ctx, stored.User.ID, userAgent, ipAddress)
	if err != nil {
		return Tokens{}, Me{}, err
	}
	me, err := s.Me(ctx, stored.User.ID)
	if err != nil {
		return Tokens{}, Me{}, err
	}
	return tokens, me, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent, ipAddress string) (Tokens, Me, error) {
	currentHash := hashToken(strings.TrimSpace(refreshToken))
	if currentHash == "" {
		return Tokens{}, Me{}, ErrInvalidRefreshToken
	}
	nextToken, err := randomToken()
	if err != nil {
		return Tokens{}, Me{}, err
	}
	session, err := s.repo.RotateSession(ctx, currentHash, hashToken(nextToken), userAgent, ipAddress, time.Now().Add(refreshTokenTTL))
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return Tokens{}, Me{}, ErrInvalidRefreshToken
		}
		return Tokens{}, Me{}, err
	}
	accessToken, err := s.signAccessToken(session.UserID, session.ID)
	if err != nil {
		return Tokens{}, Me{}, err
	}
	me, err := s.Me(ctx, session.UserID)
	if err != nil {
		return Tokens{}, Me{}, err
	}
	return Tokens{AccessToken: accessToken, RefreshToken: nextToken}, me, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	tokenHash := hashToken(strings.TrimSpace(refreshToken))
	if tokenHash == "" {
		return ErrInvalidRefreshToken
	}
	session, err := s.repo.RevokeSessionByTokenHash(ctx, tokenHash)
	if errors.Is(err, errRepoNotFound) {
		return nil // already signed out
	}
	if err != nil {
		return err
	}
	s.realtime.DisconnectSession(session.UserID, session.ID)
	return nil
}

func (s *Service) Me(ctx context.Context, userID string) (Me, error) {
	me, err := s.repo.GetMe(ctx, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return Me{}, ErrUserNotFound
		}
		return Me{}, err
	}
	return me, nil
}

// RequestPasswordReset emails an 8-digit recovery code. It never reveals
// whether the email is registered.
func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	normalizedEmail, err := NormalizeEmail(email)
	if err != nil {
		return ErrInvalidEmail
	}
	stored, err := s.repo.GetUserAuthByEmail(ctx, normalizedEmail)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return nil
		}
		return err
	}

	code, err := randomDigits(8)
	if err != nil {
		return err
	}
	created, err := s.repo.CreateResetCode(ctx, stored.User.ID, hashResetCode(stored.User.ID, code), time.Now().Add(resetCodeTTL), resetCodeMinInterval)
	if err != nil || !created {
		return err
	}

	body := fmt.Sprintf("Bonjour,\n\nVoici votre code de récupération Meetsme : %s\n\nIl expire dans 15 minutes. Si vous n'êtes pas à l'origine de cette demande, ignorez cet email.\n", code)
	// Delivered in the background: waiting for the mail server would make the
	// response slower for registered emails, and so reveal them.
	s.mails.Add(1)
	go func() {
		defer s.mails.Done()
		mailCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), mailTimeout)
		defer cancel()
		if err := s.mailer.Send(mailCtx, stored.User.Email, "Votre code de récupération Meetsme", body); err != nil {
			// The code exists; the user can retry after the minimum interval.
			log.Printf(`{"event":"password_reset_mail_failed","error":%q}`, err.Error())
		}
	}()
	return nil
}

// WaitForMails blocks until pending emails are delivered or have timed out.
// Call it once the HTTP server no longer accepts requests.
func (s *Service) WaitForMails() {
	s.mails.Wait()
}

// ResetPassword verifies the code, sets the new password and signs the user
// out of every device.
func (s *Service) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	normalizedEmail, err := NormalizeEmail(email)
	if err != nil {
		return ErrInvalidResetCode
	}
	stored, err := s.repo.GetUserAuthByEmail(ctx, normalizedEmail)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	active, err := s.repo.ActiveResetCode(ctx, stored.User.ID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	claimed, err := s.repo.ClaimResetAttempt(ctx, active.ID, resetCodeMaxAttempts)
	if err != nil {
		return err
	}
	if !claimed {
		return ErrInvalidResetCode
	}
	candidate := hashResetCode(stored.User.ID, strings.TrimSpace(code))
	if subtle.ConstantTimeCompare([]byte(candidate), []byte(active.CodeHash)) != 1 {
		return ErrInvalidResetCode
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.CompletePasswordReset(ctx, stored.User.ID, active.ID, string(hash)); err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	s.realtime.Disconnect(stored.User.ID)
	return nil
}

// ChangePassword replaces the password after re-checking the current one. The
// session making the change stays signed in; every other device is signed out.
func (s *Service) ChangePassword(ctx context.Context, userID, sessionID, currentPassword, newPassword string) error {
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	stored, err := s.repo.GetUserAuthByID(ctx, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(currentPassword)); err != nil {
		return ErrWrongPassword
	}
	if newPassword == currentPassword {
		return ErrSamePassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.ChangePassword(ctx, userID, sessionID, stored.PasswordHash, string(hash)); err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrWrongPassword // changed by another request meanwhile
		}
		return err
	}
	s.realtime.DisconnectOtherSessions(userID, sessionID)
	return nil
}

// RunMaintenance purges expired sessions and recovery codes now and then
// every interval, until ctx is done.
func (s *Service) RunMaintenance(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := s.repo.PurgeExpired(ctx); err != nil && ctx.Err() == nil {
			log.Printf(`{"event":"auth_purge_failed","error":%q}`, err.Error())
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// DeleteAccount permanently deletes the account and all associated data
// after re-checking the password.
func (s *Service) DeleteAccount(ctx context.Context, userID, password string) error {
	stored, err := s.repo.GetUserAuthByID(ctx, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)); err != nil {
		return ErrWrongPassword
	}

	deleted, err := s.repo.DeleteUser(ctx, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	for _, key := range deleted.StorageKeys {
		if err := s.storage.Delete(ctx, key); err != nil {
			log.Printf(`{"event":"account_delete_file_failed","key":%q,"error":%q}`, key, err.Error())
		}
	}
	for _, partner := range deleted.Partners {
		s.realtime.Publish(partner.PartnerID, realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": partner.MatchID}})
	}
	s.realtime.Disconnect(userID)
	return nil
}

func (s *Service) issueSessionTokens(ctx context.Context, userID, userAgent, ipAddress string) (Tokens, error) {
	refreshToken, err := randomToken()
	if err != nil {
		return Tokens{}, err
	}
	session, err := s.repo.CreateSession(ctx, userID, hashToken(refreshToken), userAgent, ipAddress, time.Now().Add(refreshTokenTTL))
	if err != nil {
		return Tokens{}, err
	}
	accessToken, err := s.signAccessToken(userID, session.ID)
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

func (s *Service) signAccessToken(userID, sessionID string) (string, error) {
	now := time.Now()
	claims := AccessTokenClaims{
		UserID:    userID,
		SessionID: sessionID,
		Type:      "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
}

// NormalizeEmail trims, lowercases and validates an email address.
func NormalizeEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if len(normalized) < 3 || len(normalized) > 254 {
		return "", ErrInvalidEmail
	}
	parsed, err := mail.ParseAddress(normalized)
	if err != nil || parsed.Address != normalized || !strings.Contains(normalized[strings.LastIndex(normalized, "@")+1:], ".") {
		return "", ErrInvalidEmail
	}
	return normalized, nil
}

// ValidatePassword enforces the password policy.
func ValidatePassword(password string) error {
	if len([]rune(password)) < minPasswordLength || len(password) > maxPasswordBytes {
		return ErrWeakPassword
	}
	hasLetter, hasDigit := false, false
	for _, r := range password {
		switch {
		case r >= '0' && r <= '9':
			hasDigit = true
		case strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ", r) || r > 127:
			hasLetter = true
		}
	}
	if !hasLetter || !hasDigit {
		return ErrWeakPassword
	}
	return nil
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func randomDigits(n int) (string, error) {
	var sb strings.Builder
	for i := 0; i < n; i++ {
		d, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		sb.WriteByte(byte('0' + d.Int64()))
	}
	return sb.String(), nil
}

func hashToken(token string) string {
	if token == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func hashResetCode(userID, code string) string {
	sum := sha256.Sum256([]byte(userID + ":" + code))
	return hex.EncodeToString(sum[:])
}
