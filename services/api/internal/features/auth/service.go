package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"sync"
	"time"
	"unicode"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/mailer"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailExists         = apperr.Conflict("email_taken", "an account already exists for this email")
	ErrInvalidCredentials  = apperr.New(apperr.KindUnauthorized, "invalid_credentials", "invalid email or password")
	ErrInvalidRefreshToken = apperr.New(apperr.KindUnauthorized, "invalid_refresh_token", "session expired, please sign in again")
	ErrWeakPassword        = apperr.Invalid("weak_password", "password must be 8-72 characters and contain a letter and a digit")
	ErrInvalidResetCode    = apperr.Invalid("invalid_reset_code", "this code is invalid or has expired")
	ErrUserNotFound        = apperr.New(apperr.KindUnauthorized, "unauthorized", "invalid or expired session")
	ErrInvalidEmail        = apperr.Invalid("invalid_email", "please enter a valid email address")
)

const (
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 30 * 24 * time.Hour
	resetCodeTTL    = 30 * time.Minute
	// Crockford-like alphabet without ambiguous characters (0/O, 1/I/L).
	resetAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"
	resetCodeLen  = 8
)

// AccountHooks lets other features react to account lifecycle events
// without the auth feature depending on them.
type AccountHooks struct {
	// BeforeDelete returns a cleanup function that runs once the user row
	// has been deleted (e.g. removing photo files from storage).
	BeforeDelete func(ctx context.Context, userID string) (after func(), err error)
	// SessionsRevoked is called when every session of the user ends.
	SessionsRevoked func(userID string)
}

type Service struct {
	repo       Repository
	jwtSecret  []byte
	mailer     mailer.Mailer
	hooks      AccountHooks
	bcryptCost int
	dummyOnce  sync.Once
	dummy      []byte
}

func NewService(repo Repository, jwtSecret []byte, m mailer.Mailer, hooks AccountHooks) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret, mailer: m, hooks: hooks, bcryptCost: bcrypt.DefaultCost}
}

// dummyHash is a lazily computed hash with the configured cost, compared
// against when the e-mail is unknown so both paths take similar time.
func (s *Service) dummyHash() []byte {
	s.dummyOnce.Do(func() {
		s.dummy, _ = bcrypt.GenerateFromPassword([]byte("timing-equaliser-password-1"), s.bcryptCost)
	})
	return s.dummy
}

// SetBcryptCost is used by tests to keep hashing fast.
func (s *Service) SetBcryptCost(cost int) { s.bcryptCost = cost }

func (s *Service) Register(ctx context.Context, email, password, userAgent, ip string) (Tokens, User, error) {
	email, err := ValidateEmail(email)
	if err != nil {
		return Tokens{}, User{}, err
	}
	if err := ValidatePassword(password); err != nil {
		return Tokens{}, User{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return Tokens{}, User{}, err
	}
	user, err := s.repo.CreateUser(ctx, email, string(hash))
	if err != nil {
		if errors.Is(err, errRepoEmailExists) {
			return Tokens{}, User{}, ErrEmailExists
		}
		return Tokens{}, User{}, err
	}
	tokens, err := s.issueSession(ctx, user.ID, userAgent, ip)
	return tokens, user, err
}

func (s *Service) Login(ctx context.Context, email, password, userAgent, ip string) (Tokens, User, error) {
	stored, err := s.repo.GetUserByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			// Burn comparable CPU time to avoid user enumeration by timing.
			_ = bcrypt.CompareHashAndPassword(s.dummyHash(), []byte(password))
			return Tokens{}, User{}, ErrInvalidCredentials
		}
		return Tokens{}, User{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)) != nil {
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	tokens, err := s.issueSession(ctx, stored.ID, userAgent, ip)
	return tokens, stored.User, err
}

func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent, ip string) (Tokens, User, error) {
	oldHash := hashToken(strings.TrimSpace(refreshToken))
	if oldHash == "" {
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	next, err := randomToken()
	if err != nil {
		return Tokens{}, User{}, err
	}
	session, err := s.repo.RotateSession(ctx, oldHash, hashToken(next), userAgent, ip, time.Now().Add(refreshTokenTTL))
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
	access, err := s.signAccessToken(session.UserID, session.ID)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: next}, stored.User, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	h := hashToken(strings.TrimSpace(refreshToken))
	if h == "" {
		return ErrInvalidRefreshToken
	}
	userID, err := s.repo.RevokeSessionByTokenHash(ctx, h)
	if err != nil {
		return err
	}
	// Close live sockets; the member's other devices reconnect with their
	// own (still valid) sessions.
	if userID != "" && s.hooks.SessionsRevoked != nil {
		s.hooks.SessionsRevoked(userID)
	}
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

// SessionActive is used by the auth middleware on every request.
func (s *Service) SessionActive(ctx context.Context, userID, sessionID string) bool {
	ok, err := s.repo.SessionActive(ctx, userID, sessionID)
	return err == nil && ok
}

// RequestPasswordReset always succeeds from the caller's point of view so
// that the endpoint cannot be used to discover registered e-mails.
func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	normalized := NormalizeEmail(email)
	stored, err := s.repo.GetUserByEmail(ctx, normalized)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return nil
		}
		return err
	}
	code, err := randomCode()
	if err != nil {
		return err
	}
	if err := s.repo.CreateResetCode(ctx, stored.ID, hashToken(code), time.Now().Add(resetCodeTTL)); err != nil {
		return err
	}
	return s.mailer.Send(ctx, mailer.Message{
		To:      normalized,
		Subject: "Votre code de récupération",
		Body: fmt.Sprintf("Bonjour,\n\nVoici votre code pour choisir un nouveau mot de passe : %s\n\n"+
			"Il est valable 30 minutes. Si vous n'êtes pas à l'origine de cette demande, ignorez ce message.\n", code),
	})
}

func (s *Service) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	stored, err := s.repo.GetUserByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), s.bcryptCost)
	if err != nil {
		return err
	}
	normalizedCode := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
	if err := s.repo.ConsumeResetCodeAndSetPassword(ctx, stored.ID, hashToken(normalizedCode), string(hash)); err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	if s.hooks.SessionsRevoked != nil {
		s.hooks.SessionsRevoked(stored.ID)
	}
	return nil
}

// DeleteAccount permanently removes the user and every associated record.
// The password is required again to protect against a stolen session.
func (s *Service) DeleteAccount(ctx context.Context, userID, password string) error {
	stored, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)) != nil {
		return ErrInvalidCredentials
	}
	after := func() {}
	if s.hooks.BeforeDelete != nil {
		fn, err := s.hooks.BeforeDelete(ctx, userID)
		if err != nil {
			return err
		}
		if fn != nil {
			after = fn
		}
	}
	if err := s.repo.DeleteUser(ctx, userID); err != nil {
		return err
	}
	after()
	if s.hooks.SessionsRevoked != nil {
		s.hooks.SessionsRevoked(userID)
	}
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
	access, err := s.signAccessToken(userID, session.ID)
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *Service) signAccessToken(userID, sessionID string) (string, error) {
	now := time.Now()
	claims := AccessTokenClaims{
		UserID:    userID,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
}

// ValidatePassword enforces a minimal strength policy.
func ValidatePassword(password string) error {
	if len(password) < 8 || len(password) > 72 {
		return ErrWeakPassword
	}
	var letter, digit bool
	for _, r := range password {
		switch {
		case unicode.IsLetter(r):
			letter = true
		case unicode.IsDigit(r):
			digit = true
		}
	}
	if !letter || !digit {
		return ErrWeakPassword
	}
	return nil
}

// ValidateEmail normalises (trim + lowercase) and validates an address.
func ValidateEmail(email string) (string, error) {
	normalized := NormalizeEmail(email)
	if len(normalized) < 3 || len(normalized) > 254 {
		return "", ErrInvalidEmail
	}
	addr, err := mail.ParseAddress(normalized)
	if err != nil || addr.Address != normalized || !strings.Contains(normalized[strings.LastIndex(normalized, "@")+1:], ".") {
		return "", ErrInvalidEmail
	}
	return normalized, nil
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func randomCode() (string, error) {
	b := make([]byte, resetCodeLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	out := make([]byte, resetCodeLen)
	for i := range b {
		out[i] = resetAlphabet[int(b[i])%len(resetAlphabet)]
	}
	return string(out), nil
}

func hashToken(v string) string {
	if v == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}
