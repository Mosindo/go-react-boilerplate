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
	"net/mail"
	"strings"
	"time"
	"unicode"

	"example.com/api/internal/platform/mailer"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailExists         = errors.New("email already exists")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrUserNotFound        = errors.New("user not found")
	ErrWeakPassword        = errors.New("password must be 8-72 bytes and contain at least one letter and one digit")
	ErrInvalidResetCode    = errors.New("invalid or expired code")
	ErrInvalidEmail        = errors.New("invalid email address")
)

const (
	accessTokenTTL      = 15 * time.Minute
	refreshTokenTTL     = 30 * 24 * time.Hour
	resetCodeTTL        = 30 * time.Minute
	resetCodeCooldown   = time.Minute
	maxResetAttempts    = 5
	resetCodeLength     = 8
	resetCodeAlphabet   = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	minPasswordBytes    = 8
	maxPasswordBytes    = 72 // bcrypt limit
	passwordHashingCost = bcrypt.DefaultCost
)

// DeletionHook lets other features prepare for an account deletion. Prepare
// runs before the user row is deleted; the returned func runs after a
// successful deletion (e.g. remove photo files, notify former matches).
type DeletionHook interface {
	PrepareAccountDeletion(ctx context.Context, userID string) (after func(), err error)
}

type Service struct {
	repo      Repository
	jwtSecret []byte
	resetKey  []byte
	mailer    mailer.Mailer
	hooks     []DeletionHook
	// dummyHash equalises login timing for unknown emails.
	dummyHash []byte
}

func NewService(repo Repository, jwtSecret []byte, m mailer.Mailer, hooks ...DeletionHook) *Service {
	mac := hmac.New(sha256.New, jwtSecret)
	mac.Write([]byte("password-reset-v1"))
	dummy, _ := bcrypt.GenerateFromPassword([]byte("timing-equaliser-not-a-password"), passwordHashingCost)
	if m == nil {
		m = mailer.DiscardMailer{}
	}
	return &Service{repo: repo, jwtSecret: jwtSecret, resetKey: mac.Sum(nil), mailer: m, hooks: hooks, dummyHash: dummy}
}

// ValidatePassword enforces the password policy.
func ValidatePassword(password string) error {
	if len(password) < minPasswordBytes || len(password) > maxPasswordBytes {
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

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidateEmail normalises then validates an address (no display names).
func ValidateEmail(raw string) (string, error) {
	email := NormalizeEmail(raw)
	if len(email) < 3 || len(email) > 254 {
		return "", ErrInvalidEmail
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", ErrInvalidEmail
	}
	at := strings.LastIndex(email, "@")
	if at < 1 || !strings.Contains(email[at+1:], ".") {
		return "", ErrInvalidEmail
	}
	return email, nil
}

func (s *Service) Register(ctx context.Context, rawEmail, password, userAgent, ipAddress string) (Tokens, User, error) {
	email, err := ValidateEmail(rawEmail)
	if err != nil {
		return Tokens{}, User{}, err
	}
	if err := ValidatePassword(password); err != nil {
		return Tokens{}, User{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), passwordHashingCost)
	if err != nil {
		return Tokens{}, User{}, err
	}
	created, err := s.repo.CreateUser(ctx, email, string(hash))
	if err != nil {
		if errors.Is(err, ErrRepositoryEmailExists) {
			return Tokens{}, User{}, ErrEmailExists
		}
		return Tokens{}, User{}, err
	}
	user := toUser(created)
	tokens, err := s.issueSession(ctx, user.ID, userAgent, ipAddress)
	return tokens, user, err
}

func (s *Service) Login(ctx context.Context, email, password, userAgent, ipAddress string) (Tokens, User, error) {
	stored, err := s.repo.GetUserByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
			return Tokens{}, User{}, ErrInvalidCredentials
		}
		return Tokens{}, User{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)); err != nil {
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	user := toUser(stored)
	tokens, err := s.issueSession(ctx, user.ID, userAgent, ipAddress)
	return tokens, user, err
}

func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent, ipAddress string) (Tokens, User, error) {
	currentHash := hashToken(refreshToken)
	if currentHash == "" {
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	session, err := s.repo.GetActiveSessionByTokenHash(ctx, currentHash)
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

	nextRefresh, err := randomToken()
	if err != nil {
		return Tokens{}, User{}, err
	}
	if err := s.repo.RotateSessionToken(ctx, session.ID, currentHash, hashToken(nextRefresh), userAgent, ipAddress, time.Now().Add(refreshTokenTTL)); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}
	access, err := s.signAccessToken(stored.ID, session.ID)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: nextRefresh}, toUser(stored), nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	hash := hashToken(refreshToken)
	if hash == "" {
		return ErrInvalidRefreshToken
	}
	return s.repo.RevokeSessionByTokenHash(ctx, hash)
}

func (s *Service) Me(ctx context.Context, userID string) (User, error) {
	stored, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}
	return toUser(stored), nil
}

func (s *Service) SessionActive(ctx context.Context, sessionID, userID string) (bool, error) {
	return s.repo.SessionActive(ctx, sessionID, userID)
}

// ChangePassword verifies the current password, stores the new one and signs
// out every other device.
func (s *Service) ChangePassword(ctx context.Context, userID, sessionID, current, next string) error {
	stored, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(current)); err != nil {
		return ErrInvalidCredentials
	}
	if err := ValidatePassword(next); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(next), passwordHashingCost)
	if err != nil {
		return err
	}
	if err := s.repo.UpdatePassword(ctx, userID, string(hash)); err != nil {
		return err
	}
	return s.repo.RevokeUserSessions(ctx, userID, sessionID)
}

// RequestPasswordReset emails a one-time code. It never reveals whether the
// email exists.
func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	stored, err := s.repo.GetUserByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return nil
		}
		return err
	}

	if latest, err := s.repo.LatestPasswordReset(ctx, stored.ID); err == nil && time.Since(latest.CreatedAt) < resetCodeCooldown {
		return nil
	}

	code, err := randomCode()
	if err != nil {
		return err
	}
	if _, err := s.repo.CreatePasswordReset(ctx, stored.ID, s.hashResetCode(stored.ID, code), time.Now().Add(resetCodeTTL)); err != nil {
		return err
	}

	body := fmt.Sprintf("Bonjour,\n\nVotre code de réinitialisation Meetsme est : %s\n\nIl expire dans 30 minutes. Si vous n'êtes pas à l'origine de cette demande, ignorez ce message.\n", code)
	if err := s.mailer.Send(ctx, stored.Email, "Votre code de réinitialisation Meetsme", body); err != nil {
		log.Printf(`{"event":"password_reset_mail_error","error":%q}`, err.Error())
	}
	return nil
}

// ResetPassword checks a recovery code (limited attempts), sets the new
// password and revokes every session.
func (s *Service) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	stored, err := s.repo.GetUserByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	reset, err := s.repo.LatestPasswordReset(ctx, stored.ID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	if reset.Attempts >= maxResetAttempts || time.Now().After(reset.ExpiresAt) {
		return ErrInvalidResetCode
	}

	normalized := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
	if !hmac.Equal([]byte(s.hashResetCode(stored.ID, normalized)), []byte(reset.CodeHash)) {
		if err := s.repo.IncrementResetAttempts(ctx, reset.ID); err != nil {
			return err
		}
		return ErrInvalidResetCode
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), passwordHashingCost)
	if err != nil {
		return err
	}
	if err := s.repo.ConsumePasswordReset(ctx, reset.ID, stored.ID, string(hash)); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	return nil
}

// DeleteAccount permanently deletes the account and associated data after
// re-confirming the password.
func (s *Service) DeleteAccount(ctx context.Context, userID, password string) error {
	stored, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)); err != nil {
		return ErrInvalidCredentials
	}

	afters := make([]func(), 0, len(s.hooks))
	for _, hook := range s.hooks {
		after, err := hook.PrepareAccountDeletion(ctx, userID)
		if err != nil {
			return err
		}
		if after != nil {
			afters = append(afters, after)
		}
	}
	if err := s.repo.DeleteUser(ctx, userID); err != nil {
		return err
	}
	for _, after := range afters {
		after()
	}
	return nil
}

func (s *Service) issueSession(ctx context.Context, userID, userAgent, ipAddress string) (Tokens, error) {
	refresh, err := randomToken()
	if err != nil {
		return Tokens{}, err
	}
	session, err := s.repo.CreateSession(ctx, userID, hashToken(refresh), userAgent, ipAddress, time.Now().Add(refreshTokenTTL))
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
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
}

func (s *Service) hashResetCode(userID, code string) string {
	mac := hmac.New(sha256.New, s.resetKey)
	mac.Write([]byte(userID))
	mac.Write([]byte{0})
	mac.Write([]byte(code))
	return hex.EncodeToString(mac.Sum(nil))
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func randomCode() (string, error) {
	buf := make([]byte, resetCodeLength)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, resetCodeLength)
	for i, b := range buf {
		out[i] = resetCodeAlphabet[int(b)%len(resetCodeAlphabet)]
	}
	return string(out), nil
}

func hashToken(token string) string {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(trimmed))
	return hex.EncodeToString(sum[:])
}

func toUser(stored StoredUser) User {
	return User{
		ID:              stored.ID,
		Email:           stored.Email,
		CreatedAt:       stored.CreatedAt,
		HasProfile:      stored.HasProfile,
		PhotoCount:      stored.PhotoCount,
		ProfileComplete: stored.HasProfile && stored.PhotoCount > 0,
	}
}
