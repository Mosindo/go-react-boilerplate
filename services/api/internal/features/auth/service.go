package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/mail"
	"strings"
	"time"
	"unicode"

	"example.com/api/internal/platform/authn"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/storage"
	"golang.org/x/crypto/bcrypt"
)

const (
	refreshTokenTTL   = 30 * 24 * time.Hour
	passwordResetTTL  = 30 * time.Minute
	maxResetAttempts  = 5
	minPasswordLength = 8
	maxPasswordLength = 72 // bcrypt only accepts 72 bytes
	resetCodeDigits   = 6
	maxEmailLength    = 254
)

var (
	ErrEmailExists         = httpx.Conflict("email_exists", "an account already exists for this email")
	ErrInvalidCredentials  = httpx.Unauthorized("invalid_credentials", "invalid email or password")
	ErrInvalidRefreshToken = httpx.Unauthorized("invalid_refresh_token", "session expired, please sign in again")
	ErrInvalidEmail        = httpx.BadRequest("invalid_email", "please enter a valid email address")
	ErrWeakPassword        = httpx.BadRequest("weak_password", "password must be 8-72 bytes and contain a letter and a digit")
	ErrInvalidResetCode    = httpx.BadRequest("invalid_reset_code", "this code is invalid or has expired")
	ErrWrongPassword       = httpx.Forbidden("wrong_password", "current password is incorrect")
	ErrUserNotFound        = httpx.Unauthorized("user_not_found", "account not found")
)

// SessionTerminator closes realtime connections when sessions are revoked.
type SessionTerminator interface {
	DisconnectUser(userID string)
	DisconnectSession(userID, sessionID string)
	DisconnectOtherSessions(userID, keepSessionID string)
}

type Service struct {
	repo          Repository
	authenticator *authn.Authenticator
	mailer        mailer.Mailer
	storage       storage.Storage
	terminator    SessionTerminator
	codeSecret    []byte
	// dummyHash equalizes login timing for unknown emails.
	dummyHash []byte
}

func NewService(repo Repository, authenticator *authn.Authenticator, mail mailer.Mailer, store storage.Storage, terminator SessionTerminator, secret []byte) *Service {
	dummy, _ := bcrypt.GenerateFromPassword([]byte("timing-equalizer-password-1"), bcrypt.DefaultCost)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("password-reset-codes"))
	return &Service{
		repo:          repo,
		authenticator: authenticator,
		mailer:        mail,
		storage:       store,
		terminator:    terminator,
		codeSecret:    mac.Sum(nil),
		dummyHash:     dummy,
	}
}

func (s *Service) Register(ctx context.Context, email, password, userAgent, ip string) (Tokens, User, error) {
	normalized, err := NormalizeEmail(email)
	if err != nil {
		return Tokens{}, User{}, err
	}
	if err := ValidatePassword(password); err != nil {
		return Tokens{}, User{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return Tokens{}, User{}, err
	}
	user, err := s.repo.CreateUser(ctx, normalized, string(hash))
	if err != nil {
		if errors.Is(err, errRepoEmailExists) {
			return Tokens{}, User{}, ErrEmailExists
		}
		return Tokens{}, User{}, err
	}
	tokens, err := s.issueSession(ctx, user.ID, userAgent, ip)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return tokens, user, nil
}

func (s *Service) Login(ctx context.Context, email, password, userAgent, ip string) (Tokens, User, error) {
	normalized, err := NormalizeEmail(email)
	if err != nil {
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	stored, err := s.repo.GetUserByEmail(ctx, normalized)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
			return Tokens{}, User{}, ErrInvalidCredentials
		}
		return Tokens{}, User{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)) != nil {
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	tokens, err := s.issueSession(ctx, stored.ID, userAgent, ip)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return tokens, stored.User, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent, ip string) (Tokens, User, error) {
	currentHash := hashToken(refreshToken)
	if currentHash == "" {
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	session, err := s.repo.GetActiveSessionByTokenHash(ctx, currentHash)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}
	stored, err := s.repo.GetUserByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}

	next, err := randomToken()
	if err != nil {
		return Tokens{}, User{}, err
	}
	if err := s.repo.RotateSessionToken(ctx, session.ID, currentHash, hashToken(next), userAgent, ip, time.Now().Add(refreshTokenTTL)); err != nil {
		if errors.Is(err, errRepoNotFound) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}
	access, err := s.authenticator.Sign(session.UserID, session.ID)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: next}, stored.User, nil
}

// Logout revokes the session owning the refresh token. Unknown tokens are ignored (idempotent).
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	tokenHash := hashToken(refreshToken)
	if tokenHash == "" {
		return nil
	}
	session, err := s.repo.RevokeSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return nil
		}
		return err
	}
	s.terminator.DisconnectSession(session.UserID, session.ID)
	return nil
}

func (s *Service) Me(ctx context.Context, userID string) (User, error) {
	stored, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}
	return stored.User, nil
}

// ForgotPassword emails a one-time 6-digit code. It never reveals whether the email exists.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	normalized, err := NormalizeEmail(email)
	if err != nil {
		return err
	}
	stored, err := s.repo.GetUserByEmail(ctx, normalized)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return nil
		}
		return err
	}
	code, err := randomDigits(resetCodeDigits)
	if err != nil {
		return err
	}
	if err := s.repo.CreatePasswordReset(ctx, stored.ID, s.hashResetCode(stored.ID, code), time.Now().Add(passwordResetTTL)); err != nil {
		return err
	}
	body := fmt.Sprintf(
		"Bonjour,\n\nVoici votre code de réinitialisation Lueur : %s\n\nIl expire dans 30 minutes. Si vous n'êtes pas à l'origine de cette demande, ignorez cet email.\n",
		code,
	)
	if err := s.mailer.Send(ctx, stored.Email, "Votre code de réinitialisation", body); err != nil {
		// The response stays identical to avoid account enumeration; the failure is logged.
		log.Printf(`{"event":"password_reset_mail_failed","error":%q}`, err.Error())
	}
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	normalized, err := NormalizeEmail(email)
	if err != nil {
		return ErrInvalidResetCode
	}
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	stored, err := s.repo.GetUserByEmail(ctx, normalized)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	reset, err := s.repo.GetActivePasswordReset(ctx, stored.ID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	allowed, err := s.repo.ConsumeResetAttempt(ctx, reset.ID, maxResetAttempts)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrInvalidResetCode
	}
	expected := s.hashResetCode(stored.ID, strings.TrimSpace(code))
	if !hmac.Equal([]byte(expected), []byte(reset.CodeHash)) {
		return ErrInvalidResetCode
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.ConsumePasswordReset(ctx, reset.ID, stored.ID, string(hash)); err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	s.terminator.DisconnectUser(stored.ID)
	return nil
}

// ChangePassword updates the password and revokes every other session.
func (s *Service) ChangePassword(ctx context.Context, userID, sessionID, current, next string) error {
	stored, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(current)) != nil {
		return ErrWrongPassword
	}
	if err := ValidatePassword(next); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.UpdatePasswordHash(ctx, userID, string(hash)); err != nil {
		return err
	}
	if err := s.repo.RevokeUserSessions(ctx, userID, sessionID); err != nil {
		return err
	}
	s.terminator.DisconnectOtherSessions(userID, sessionID)
	return nil
}

// DeleteAccount permanently erases the account, all associated rows and the photo files.
func (s *Service) DeleteAccount(ctx context.Context, userID, password string) error {
	stored, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)) != nil {
		return ErrWrongPassword
	}
	keys, err := s.repo.DeleteUser(ctx, userID)
	if err != nil {
		return err
	}
	for _, key := range keys {
		if err := s.storage.Delete(ctx, key); err != nil {
			log.Printf(`{"event":"photo_file_delete_failed","key":%q,"error":%q}`, key, err.Error())
		}
	}
	s.terminator.DisconnectUser(userID)
	return nil
}

func (s *Service) issueSession(ctx context.Context, userID, userAgent, ip string) (Tokens, error) {
	refresh, err := randomToken()
	if err != nil {
		return Tokens{}, err
	}
	session, err := s.repo.CreateSession(ctx, userID, hashToken(refresh), userAgent, ip, time.Now().Add(refreshTokenTTL))
	if err != nil {
		return Tokens{}, err
	}
	access, err := s.authenticator.Sign(userID, session.ID)
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *Service) hashResetCode(userID, code string) string {
	mac := hmac.New(sha256.New, s.codeSecret)
	mac.Write([]byte(userID + ":" + code))
	return hex.EncodeToString(mac.Sum(nil))
}

// NormalizeEmail trims, lowercases and validates an email address.
func NormalizeEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if normalized == "" || len(normalized) > maxEmailLength {
		return "", ErrInvalidEmail
	}
	addr, err := mail.ParseAddress(normalized)
	if err != nil || addr.Address != normalized || !strings.Contains(normalized[strings.LastIndex(normalized, "@")+1:], ".") {
		return "", ErrInvalidEmail
	}
	return normalized, nil
}

// ValidatePassword enforces the password policy: 8-72 bytes, at least one letter and one digit.
func ValidatePassword(password string) error {
	if len(password) < minPasswordLength || len(password) > maxPasswordLength {
		return ErrWeakPassword
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return ErrWeakPassword
	}
	return nil
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func randomDigits(n int) (string, error) {
	var b strings.Builder
	for i := 0; i < n; i++ {
		d, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		b.WriteByte(byte('0' + d.Int64()))
	}
	return b.String(), nil
}

func hashToken(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
