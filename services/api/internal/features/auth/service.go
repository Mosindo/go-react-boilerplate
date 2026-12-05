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
	"strings"
	"time"
	"unicode"

	platformerrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/realtime"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailExists         = platformerrors.Conflict("email_exists", "an account already exists for this email")
	ErrInvalidCredentials  = platformerrors.Unauthorized("invalid_credentials", "invalid email or password")
	ErrInvalidRefreshToken = platformerrors.Unauthorized("invalid_refresh_token", "session expired, please sign in again")
	ErrWeakPassword        = platformerrors.Invalid("weak_password", "password must be 8 to 72 characters and contain a letter and a digit")
	ErrInvalidEmail        = platformerrors.Invalid("invalid_email", "invalid email address")
	ErrInvalidResetCode    = platformerrors.Invalid("invalid_reset_code", "invalid or expired code")
	ErrWrongPassword       = platformerrors.Forbidden("wrong_password", "current password is incorrect")
	ErrUserNotFound        = platformerrors.Unauthorized("user_not_found", "account not found")
)

const (
	accessTokenTTL      = 15 * time.Minute
	refreshTokenTTL     = 30 * 24 * time.Hour
	resetCodeTTL        = 30 * time.Minute
	resetCodeCooldown   = time.Minute
	resetCodeMaxAttempt = 5
	resetCodeLength     = 8
	resetCodeAlphabet   = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

// MediaRemover deletes stored files after account deletion.
type MediaRemover interface {
	Delete(key string) error
}

// Realtime closes live connections of revoked sessions and announces
// matches dissolved by an account deletion.
type Realtime interface {
	DisconnectUser(userID string)
	DisconnectSessions(userID string, sessionIDs []string)
	Publish(userID string, event realtime.Event)
}

type Service struct {
	repo        Repository
	jwtSecret   []byte
	mailer      mailer.Mailer
	media       MediaRemover
	connections Realtime
	now         func() time.Time
	// dummyHash is compared against when an email is unknown so that login
	// timing does not reveal whether an account exists.
	dummyHash []byte
}

func NewService(repo Repository, jwtSecret []byte, m mailer.Mailer, media MediaRemover, connections Realtime) *Service {
	dummy, _ := bcrypt.GenerateFromPassword([]byte("timing-equaliser-password-1"), bcrypt.DefaultCost)
	return &Service{
		repo:        repo,
		jwtSecret:   jwtSecret,
		mailer:      m,
		media:       media,
		connections: connections,
		now:         time.Now,
		dummyHash:   dummy,
	}
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validEmail(email string) bool {
	at := strings.LastIndex(email, "@")
	return len(email) >= 3 && len(email) <= 254 && at > 0 && at < len(email)-1 &&
		!strings.ContainsAny(email, " \t\r\n") && strings.Contains(email[at:], ".")
}

// ValidatePassword enforces the password policy. bcrypt ignores bytes beyond
// 72, so longer passwords are rejected instead of silently truncated.
func ValidatePassword(password string) error {
	if len(password) < 8 || len(password) > 72 {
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

func (s *Service) Register(ctx context.Context, email, password, userAgent, ip string) (Tokens, User, error) {
	normalized := NormalizeEmail(email)
	if !validEmail(normalized) {
		return Tokens{}, User{}, ErrInvalidEmail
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
	tokens, err := s.issueSession(ctx, user, userAgent, ip)
	return tokens, user, err
}

func (s *Service) Login(ctx context.Context, email, password, userAgent, ip string) (Tokens, User, error) {
	user, hash, err := s.repo.GetUserAuthByEmail(ctx, NormalizeEmail(email))
	if errors.Is(err, errRepoNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	if err != nil {
		return Tokens{}, User{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	tokens, err := s.issueSession(ctx, user, userAgent, ip)
	return tokens, user, err
}

func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent, ip string) (Tokens, User, error) {
	currentHash := hashToken(strings.TrimSpace(refreshToken))
	session, err := s.repo.GetActiveSessionByTokenHash(ctx, currentHash)
	if errors.Is(err, errRepoNotFound) {
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	if err != nil {
		return Tokens{}, User{}, err
	}
	user, _, err := s.repo.GetUserAuthByID(ctx, session.UserID)
	if errors.Is(err, errRepoNotFound) {
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	if err != nil {
		return Tokens{}, User{}, err
	}
	next, err := randomToken()
	if err != nil {
		return Tokens{}, User{}, err
	}
	if err := s.repo.RotateSessionToken(ctx, session.ID, currentHash, hashToken(next), userAgent, ip, s.now().Add(refreshTokenTTL)); err != nil {
		if errors.Is(err, errRepoNotFound) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}
	access, err := s.signAccessToken(user.ID, session.ID)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: next}, user, nil
}

// Logout is idempotent: an unknown or already revoked token is not an error.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	session, err := s.repo.RevokeSessionByTokenHash(ctx, hashToken(strings.TrimSpace(refreshToken)))
	if errors.Is(err, errRepoNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	s.connections.DisconnectSessions(session.UserID, []string{session.ID})
	return nil
}

func (s *Service) Me(ctx context.Context, userID string) (User, error) {
	user, _, err := s.repo.GetUserAuthByID(ctx, userID)
	if errors.Is(err, errRepoNotFound) {
		return User{}, ErrUserNotFound
	}
	return user, err
}

func (s *Service) IsSessionActive(ctx context.Context, sessionID, userID string) (bool, error) {
	return s.repo.IsSessionActive(ctx, sessionID, userID)
}

// ForgotPassword always succeeds from the caller's point of view so the
// endpoint cannot be used to discover which emails have an account.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	user, _, err := s.repo.GetUserAuthByEmail(ctx, NormalizeEmail(email))
	if errors.Is(err, errRepoNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	last, err := s.repo.LatestResetTokenCreatedAt(ctx, user.ID)
	if err != nil {
		return err
	}
	if last != nil && s.now().Sub(*last) < resetCodeCooldown {
		return nil
	}
	code, err := randomCode()
	if err != nil {
		return err
	}
	if err := s.repo.CreateResetToken(ctx, user.ID, s.hashResetCode(user.ID, code), s.now().Add(resetCodeTTL)); err != nil {
		return err
	}
	// Sent asynchronously so response time does not reveal whether the
	// address has an account.
	to := user.Email
	body := fmt.Sprintf("Bonjour,\n\nVoici votre code de récupération Braise : %s\n\nIl expire dans 30 minutes. Si vous n'êtes pas à l'origine de cette demande, ignorez ce message.\n", code)
	go func() {
		sendCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := s.mailer.Send(sendCtx, to, "Votre code de récupération Braise", body); err != nil {
			log.Printf(`{"event":"password_reset_mail_failed","error":%q}`, err.Error())
		}
	}()
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	user, _, err := s.repo.GetUserAuthByEmail(ctx, NormalizeEmail(email))
	if errors.Is(err, errRepoNotFound) {
		return ErrInvalidResetCode
	}
	if err != nil {
		return err
	}
	token, err := s.repo.GetActiveResetToken(ctx, user.ID)
	if errors.Is(err, errRepoNotFound) {
		return ErrInvalidResetCode
	}
	if err != nil {
		return err
	}
	allowed, err := s.repo.ReserveResetAttempt(ctx, token.ID, resetCodeMaxAttempt)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrInvalidResetCode
	}
	normalizedCode := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), " ", ""))
	if !hmac.Equal([]byte(token.CodeHash), []byte(s.hashResetCode(user.ID, normalizedCode))) {
		return ErrInvalidResetCode
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.ConsumeResetTokenAndSetPassword(ctx, token.ID, user.ID, string(hash)); err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	s.connections.DisconnectUser(user.ID)
	return nil
}

func (s *Service) ChangePassword(ctx context.Context, userID, sessionID, current, next string) error {
	if err := ValidatePassword(next); err != nil {
		return err
	}
	if err := s.verifyPassword(ctx, userID, current); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	revoked, err := s.repo.UpdatePasswordRevokingOtherSessions(ctx, userID, string(hash), sessionID)
	if err != nil {
		return err
	}
	s.connections.DisconnectSessions(userID, revoked)
	return nil
}

func (s *Service) DeleteAccount(ctx context.Context, userID, password string) error {
	if err := s.verifyPassword(ctx, userID, password); err != nil {
		return err
	}
	keys, matches, err := s.repo.DeleteUser(ctx, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	for _, key := range keys {
		if err := s.media.Delete(key); err != nil {
			log.Printf(`{"event":"media_cleanup_failed","error":%q}`, err.Error())
		}
	}
	s.connections.DisconnectUser(userID)
	for _, m := range matches {
		s.connections.Publish(m.OtherID, realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": m.MatchID}})
	}
	return nil
}

func (s *Service) verifyPassword(ctx context.Context, userID, password string) error {
	_, hash, err := s.repo.GetUserAuthByID(ctx, userID)
	if errors.Is(err, errRepoNotFound) {
		return ErrUserNotFound
	}
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return ErrWrongPassword
	}
	return nil
}

func (s *Service) issueSession(ctx context.Context, user User, userAgent, ip string) (Tokens, error) {
	refresh, err := randomToken()
	if err != nil {
		return Tokens{}, err
	}
	sessionID, err := s.repo.CreateSession(ctx, user.ID, hashToken(refresh), userAgent, ip, s.now().Add(refreshTokenTTL))
	if err != nil {
		return Tokens{}, err
	}
	access, err := s.signAccessToken(user.ID, sessionID)
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *Service) signAccessToken(userID, sessionID string) (string, error) {
	now := s.now()
	claims := middleware.AccessClaims{
		UserID:    userID,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    middleware.TokenIssuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
}

func (s *Service) hashResetCode(userID, code string) string {
	h := hmac.New(sha256.New, s.jwtSecret)
	h.Write([]byte("password-reset|" + userID + "|" + code))
	return hex.EncodeToString(h.Sum(nil))
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func randomCode() (string, error) {
	var b strings.Builder
	max := big.NewInt(int64(len(resetCodeAlphabet)))
	for i := 0; i < resetCodeLength; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b.WriteByte(resetCodeAlphabet[n.Int64()])
	}
	return b.String(), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
