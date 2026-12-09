package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/mail"
	"strings"
	"time"
	"unicode"

	"example.com/api/internal/platform/authtoken"
	apperr "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/mailer"
	"golang.org/x/crypto/bcrypt"
)

const (
	refreshTokenTTL  = 30 * 24 * time.Hour
	passwordResetTTL = 30 * time.Minute
	minPasswordLen   = 8
	// bcrypt ignores bytes beyond 72; reject longer passwords explicitly.
	maxPasswordBytes = 72
)

var (
	ErrEmailExists         = apperr.Conflict("email_taken", "un compte existe déjà avec cet email")
	ErrInvalidEmail        = apperr.BadRequest("invalid_email", "adresse email invalide")
	ErrWeakPassword        = apperr.BadRequest("weak_password", "le mot de passe doit contenir au moins 8 caractères, dont une lettre et un chiffre")
	ErrPasswordTooLong     = apperr.BadRequest("password_too_long", "le mot de passe est trop long (72 octets maximum)")
	ErrInvalidCredentials  = apperr.Unauthorized("invalid_credentials", "email ou mot de passe incorrect")
	ErrInvalidRefreshToken = apperr.Unauthorized("invalid_refresh_token", "session expirée, reconnectez-vous")
	ErrInvalidResetCode    = apperr.BadRequest("invalid_reset_code", "code invalide ou expiré")
	ErrWrongPassword       = apperr.Forbidden("wrong_password", "mot de passe incorrect")
	ErrUserNotFound        = apperr.Unauthorized("user_not_found", "compte introuvable")
)

// dummyHash lets Login spend the same bcrypt time for unknown emails, so
// response timing does not reveal which addresses have an account.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("timing-equaliser-password-1"), bcrypt.DefaultCost)

// MediaDeleter removes stored files when an account is deleted.
type MediaDeleter interface {
	Delete(key string) error
}

type Service struct {
	repo      Repository
	jwtSecret []byte
	mailer    mailer.Mailer
	media     MediaDeleter
	now       func() time.Time
}

func NewService(repo Repository, jwtSecret []byte, m mailer.Mailer, media MediaDeleter) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret, mailer: m, media: media, now: time.Now}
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
		if errors.Is(err, ErrRepositoryEmailExists) {
			return Tokens{}, User{}, ErrEmailExists
		}
		return Tokens{}, User{}, err
	}
	tokens, err := s.issueSession(ctx, user.ID, userAgent, ip)
	return tokens, user, err
}

func (s *Service) Login(ctx context.Context, email, password, userAgent, ip string) (Tokens, User, error) {
	normalized, err := NormalizeEmail(email)
	if err != nil {
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	stored, err := s.repo.GetUserByEmail(ctx, normalized)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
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
	_ = s.repo.TouchUser(ctx, stored.ID)
	return tokens, stored.User, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent, ip string) (Tokens, User, error) {
	current := hashToken(refreshToken)
	if current == "" {
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	next, err := randomToken(32)
	if err != nil {
		return Tokens{}, User{}, err
	}
	session, err := s.repo.RotateSession(ctx, current, hashToken(next), userAgent, ip, s.now().Add(refreshTokenTTL))
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}
	stored, err := s.repo.GetUserByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return Tokens{}, User{}, ErrUserNotFound
		}
		return Tokens{}, User{}, err
	}
	access, err := authtoken.Sign(s.jwtSecret, session.UserID, session.ID, s.now())
	if err != nil {
		return Tokens{}, User{}, err
	}
	_ = s.repo.TouchUser(ctx, session.UserID)
	return Tokens{AccessToken: access, RefreshToken: next}, stored.User, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	hash := hashToken(refreshToken)
	if hash == "" {
		return nil
	}
	return s.repo.RevokeSession(ctx, hash)
}

func (s *Service) Me(ctx context.Context, userID string) (User, error) {
	stored, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}
	return stored.User, nil
}

// ForgotPassword emails a one-time reset code when the account exists. It
// never reveals whether the email is registered.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	normalized, err := NormalizeEmail(email)
	if err != nil {
		return nil
	}
	stored, err := s.repo.GetUserByEmail(ctx, normalized)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return nil
		}
		return err
	}
	code, err := GenerateResetCode()
	if err != nil {
		return err
	}
	if err := s.repo.CreatePasswordReset(ctx, stored.ID, hashToken(NormalizeResetCode(code)), s.now().Add(passwordResetTTL)); err != nil {
		return err
	}
	body := fmt.Sprintf(
		"Bonjour,\n\nVoici votre code de réinitialisation Lueur : %s\n\nIl expire dans 30 minutes. Si vous n'êtes pas à l'origine de cette demande, ignorez ce message.\n",
		code,
	)
	if err := s.mailer.Send(ctx, stored.Email, "Votre code de réinitialisation Lueur", body); err != nil {
		// The request still succeeds from the client's point of view so the
		// endpoint cannot be used to probe for accounts.
		log.Printf(`{"event":"password_reset_mail_error","error":%q}`, err.Error())
	}
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, code, password string) error {
	if err := ValidatePassword(password); err != nil {
		return err
	}
	normalized := NormalizeResetCode(code)
	if len(normalized) != resetCodeLength {
		return ErrInvalidResetCode
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if _, err := s.repo.ConsumePasswordReset(ctx, hashToken(normalized), string(hash)); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	return nil
}

// DeleteAccount permanently removes the user and their data after
// re-checking the password.
func (s *Service) DeleteAccount(ctx context.Context, userID, password string) error {
	stored, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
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
		if err := s.media.Delete(key); err != nil {
			log.Printf(`{"event":"account_delete_media_error","key":%q,"error":%q}`, key, err.Error())
		}
	}
	return nil
}

// SessionActive is used by the auth middleware and the realtime handshake.
func (s *Service) SessionActive(ctx context.Context, userID, sessionID string) (bool, error) {
	return s.repo.SessionActive(ctx, userID, sessionID)
}

func (s *Service) issueSession(ctx context.Context, userID, userAgent, ip string) (Tokens, error) {
	refresh, err := randomToken(32)
	if err != nil {
		return Tokens{}, err
	}
	session, err := s.repo.CreateSession(ctx, userID, hashToken(refresh), userAgent, ip, s.now().Add(refreshTokenTTL))
	if err != nil {
		return Tokens{}, err
	}
	access, err := authtoken.Sign(s.jwtSecret, userID, session.ID, s.now())
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: refresh}, nil
}

// NormalizeEmail trims, lowercases and validates an email address.
func NormalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" || len(email) > 254 {
		return "", ErrInvalidEmail
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || parsed.Name != "" {
		return "", ErrInvalidEmail
	}
	at := strings.LastIndex(email, "@")
	if at < 1 || !strings.Contains(email[at+1:], ".") {
		return "", ErrInvalidEmail
	}
	return email, nil
}

// ValidatePassword enforces a minimal strength policy.
func ValidatePassword(password string) error {
	if len(password) > maxPasswordBytes {
		return ErrPasswordTooLong
	}
	if len([]rune(password)) < minPasswordLen {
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

// Reset codes use an unambiguous alphabet (no 0/O/1/I) and are shown as
// XXXXX-XXXXX: 10 symbols of 5 bits = 50 bits of entropy, which combined
// with rate limiting and a 30 minute expiry makes guessing infeasible.
const (
	resetCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	resetCodeLength   = 10
)

func GenerateResetCode() (string, error) {
	buf := make([]byte, resetCodeLength)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, 0, resetCodeLength+1)
	for i, b := range buf {
		if i == resetCodeLength/2 {
			out = append(out, '-')
		}
		out = append(out, resetCodeAlphabet[int(b)%len(resetCodeAlphabet)])
	}
	return string(out), nil
}

// NormalizeResetCode uppercases a code and strips separators and spaces.
func NormalizeResetCode(code string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(code) {
		if strings.ContainsRune(resetCodeAlphabet, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func randomToken(size int) (string, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashToken(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
