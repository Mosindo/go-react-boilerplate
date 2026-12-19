package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log"
	"math/big"
	"net/mail"
	"strings"
	"time"
	"unicode"

	"example.com/api/internal/platform/authtoken"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/storage"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidEmail        = errors.New("invalid email")
	ErrWeakPassword        = errors.New("password must be 8-72 characters and contain a letter and a digit")
	ErrEmailExists         = errors.New("email already exists")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrInvalidResetCode    = errors.New("invalid or expired reset code")
	ErrUserNotFound        = errors.New("user not found")
)

const (
	accessTokenTTL       = 15 * time.Minute
	refreshTokenTTL      = 30 * 24 * time.Hour
	resetCodeTTL         = 30 * time.Minute
	resetCodeCooldown    = 60 * time.Second
	resetCodeMaxAttempts = 5
	resetCodeLength      = 8
	resetCodeAlphabet    = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

// SocketCloser lets the service drop realtime connections of a deleted user.
type SocketCloser interface {
	DisconnectUser(userID string)
}

type Service struct {
	repo      Repository
	jwtSecret []byte
	mailer    mailer.Mailer
	storage   storage.Storage
	sockets   SocketCloser
	now       func() time.Time
	// dummyHash keeps login timing constant for unknown e-mails.
	dummyHash []byte
}

func NewService(repo Repository, jwtSecret []byte, m mailer.Mailer, s storage.Storage, sockets SocketCloser) *Service {
	dummy, _ := bcrypt.GenerateFromPassword([]byte("timing-equaliser-password-1"), bcrypt.DefaultCost)
	return &Service{repo: repo, jwtSecret: jwtSecret, mailer: m, storage: s, sockets: sockets, now: time.Now, dummyHash: dummy}
}

func NormalizeEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if len(normalized) < 3 || len(normalized) > 254 {
		return "", ErrInvalidEmail
	}
	addr, err := mail.ParseAddress(normalized)
	if err != nil || addr.Address != normalized || !strings.Contains(normalized[strings.LastIndex(normalized, "@")+1:], ".") {
		return "", ErrInvalidEmail
	}
	return normalized, nil
}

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
	user, hash, err := s.repo.GetUserByEmail(ctx, normalized)
	if errors.Is(err, ErrRepositoryNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	if err != nil {
		return Tokens{}, User{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	tokens, err := s.issueSession(ctx, user.ID, userAgent, ip)
	return tokens, user, err
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (Tokens, User, error) {
	currentHash := hashSecret(strings.TrimSpace(refreshToken))
	if currentHash == "" {
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	session, err := s.repo.GetActiveSessionByTokenHash(ctx, currentHash)
	if errors.Is(err, ErrRepositoryNotFound) {
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	if err != nil {
		return Tokens{}, User{}, err
	}
	user, _, err := s.repo.GetUserByID(ctx, session.UserID)
	if errors.Is(err, ErrRepositoryNotFound) {
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	if err != nil {
		return Tokens{}, User{}, err
	}
	next, err := randomToken()
	if err != nil {
		return Tokens{}, User{}, err
	}
	if err := s.repo.RotateSessionToken(ctx, session.ID, currentHash, hashSecret(next), s.now().Add(refreshTokenTTL)); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}
	access, err := authtoken.Issue(s.jwtSecret, user.ID, session.ID, authtoken.PurposeAccess, accessTokenTTL, s.now())
	if err != nil {
		return Tokens{}, User{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: next}, user, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	hash := hashSecret(strings.TrimSpace(refreshToken))
	if hash == "" {
		return ErrInvalidRefreshToken
	}
	userID, err := s.repo.RevokeSessionByTokenHash(ctx, hash)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidRefreshToken
		}
		return err
	}
	// Sockets of the user's other devices reconnect with a fresh ticket;
	// the one bound to the revoked session is refused.
	s.sockets.DisconnectUser(userID)
	return nil
}

func (s *Service) Me(ctx context.Context, userID string) (User, error) {
	user, _, err := s.repo.GetUserByID(ctx, userID)
	if errors.Is(err, ErrRepositoryNotFound) {
		return User{}, ErrUserNotFound
	}
	return user, err
}

func (s *Service) IsSessionActive(ctx context.Context, sessionID, userID string) (bool, error) {
	return s.repo.IsSessionActive(ctx, sessionID, userID)
}

// RequestPasswordReset never reveals whether the e-mail exists.
func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	normalized, err := NormalizeEmail(email)
	if err != nil {
		return nil
	}
	user, _, err := s.repo.GetUserByEmail(ctx, normalized)
	if errors.Is(err, ErrRepositoryNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	age, exists, err := s.repo.LatestPasswordResetAge(ctx, user.ID)
	if err != nil {
		return err
	}
	if exists && age < resetCodeCooldown {
		return nil
	}
	code, err := randomCode()
	if err != nil {
		return err
	}
	if err := s.repo.CreatePasswordReset(ctx, user.ID, hashSecret(code), s.now().Add(resetCodeTTL)); err != nil {
		return err
	}
	body := "Bonjour,\n\nVoici votre code de réinitialisation Lueur : " + code +
		"\n\nIl est valable 30 minutes. Si vous n'êtes pas à l'origine de cette demande, ignorez ce message.\n"
	if err := s.mailer.Send(ctx, user.Email, "Votre code de réinitialisation", body); err != nil {
		log.Printf(`{"event":"password_reset_mail_error","error":%q}`, err.Error())
	}
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	normalized, err := NormalizeEmail(email)
	if err != nil {
		return ErrInvalidResetCode
	}
	user, _, err := s.repo.GetUserByEmail(ctx, normalized)
	if errors.Is(err, ErrRepositoryNotFound) {
		return ErrInvalidResetCode
	}
	if err != nil {
		return err
	}
	reset, err := s.repo.GetActivePasswordReset(ctx, user.ID)
	if errors.Is(err, ErrRepositoryNotFound) {
		return ErrInvalidResetCode
	}
	if err != nil {
		return err
	}
	if reset.Attempts >= resetCodeMaxAttempts {
		return ErrInvalidResetCode
	}
	if err := s.repo.IncrementPasswordResetAttempts(ctx, reset.ID); err != nil {
		return err
	}
	normalizedCode := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), " ", ""))
	if subtle.ConstantTimeCompare([]byte(hashSecret(normalizedCode)), []byte(reset.CodeHash)) != 1 {
		return ErrInvalidResetCode
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.ConsumePasswordReset(ctx, reset.ID, user.ID, string(hash)); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	s.sockets.DisconnectUser(user.ID)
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
	if err := s.repo.UpdatePassword(ctx, userID, string(hash)); err != nil {
		return err
	}
	if err := s.repo.RevokeUserSessions(ctx, userID, sessionID); err != nil {
		return err
	}
	s.sockets.DisconnectUser(userID)
	return nil
}

// DeleteAccount permanently erases the user and every associated record and file.
func (s *Service) DeleteAccount(ctx context.Context, userID, password string) error {
	if err := s.verifyPassword(ctx, userID, password); err != nil {
		return err
	}
	keys, err := s.repo.ListPhotoKeys(ctx, userID)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteUser(ctx, userID); err != nil {
		return err
	}
	for _, key := range keys {
		if err := s.storage.Delete(ctx, key); err != nil {
			log.Printf(`{"event":"account_photo_delete_error","key":%q,"error":%q}`, key, err.Error())
		}
	}
	s.sockets.DisconnectUser(userID)
	return nil
}

func (s *Service) verifyPassword(ctx context.Context, userID, password string) error {
	_, hash, err := s.repo.GetUserByID(ctx, userID)
	if errors.Is(err, ErrRepositoryNotFound) {
		return ErrUserNotFound
	}
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return ErrInvalidCredentials
	}
	return nil
}

func (s *Service) issueSession(ctx context.Context, userID, userAgent, ip string) (Tokens, error) {
	refresh, err := randomToken()
	if err != nil {
		return Tokens{}, err
	}
	session, err := s.repo.CreateSession(ctx, userID, hashSecret(refresh), userAgent, ip, s.now().Add(refreshTokenTTL))
	if err != nil {
		return Tokens{}, err
	}
	access, err := authtoken.Issue(s.jwtSecret, userID, session.ID, authtoken.PurposeAccess, accessTokenTTL, s.now())
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: refresh}, nil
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

func hashSecret(secret string) string {
	if secret == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}
