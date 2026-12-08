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

	apperrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/mailer"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailExists         = apperrors.Conflict("email_taken", "an account already exists for this e-mail")
	ErrInvalidCredentials  = apperrors.Unauthorized("invalid_credentials", "invalid e-mail or password")
	ErrInvalidRefreshToken = apperrors.Unauthorized("invalid_refresh_token", "session expired, please sign in again")
	ErrUserNotFound        = apperrors.Unauthorized("user_not_found", "account not found")
	ErrWeakPassword        = apperrors.BadRequest("weak_password", "password must be 8 to 72 bytes and contain a letter and a digit")
	ErrInvalidResetCode    = apperrors.BadRequest("invalid_reset_code", "invalid or expired code")
	ErrWrongPassword       = apperrors.Forbidden("wrong_password", "password is incorrect")
	ErrInvalidEmail        = apperrors.BadRequest("invalid_email", "please enter a valid e-mail address")
)

const (
	accessTokenTTL       = 15 * time.Minute
	refreshTokenTTL      = 30 * 24 * time.Hour
	resetCodeTTL         = 15 * time.Minute
	maxResetCodeAttempts = 5
	resetCodeCooldown    = time.Minute
	maxPasswordBytes     = 72 // bcrypt limit
)

// AccountCleaner releases resources that live outside the database (photo files,
// realtime connections) when an account is deleted.
type AccountCleaner interface {
	CollectUserMedia(ctx context.Context, userID string) ([]string, error)
	PurgeMedia(ctx context.Context, keys []string)
	DisconnectUser(userID string)
}

type Service struct {
	repo      Repository
	jwtSecret []byte
	mailer    mailer.Mailer
	cleaner   AccountCleaner
	dummyHash []byte
	now       func() time.Time
}

func NewService(repo Repository, jwtSecret []byte, m mailer.Mailer, cleaner AccountCleaner) *Service {
	dummy, _ := bcrypt.GenerateFromPassword([]byte("timing-equalizer-password-1"), bcrypt.DefaultCost)
	return &Service{repo: repo, jwtSecret: jwtSecret, mailer: m, cleaner: cleaner, dummyHash: dummy, now: time.Now}
}

func (s *Service) Register(ctx context.Context, email, password, userAgent, ipAddress string) (Tokens, User, error) {
	normalized, err := ValidateEmail(email)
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

	created, err := s.repo.CreateUser(ctx, normalized, string(hash))
	if err != nil {
		if errors.Is(err, ErrRepositoryEmailExists) {
			return Tokens{}, User{}, ErrEmailExists
		}
		return Tokens{}, User{}, err
	}

	tokens, err := s.issueSessionTokens(ctx, created, userAgent, ipAddress)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return tokens, created, nil
}

func (s *Service) Login(ctx context.Context, email, password, userAgent, ipAddress string) (Tokens, User, error) {
	stored, err := s.repo.GetUserAuthByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			// Equalize timing with the "wrong password" path to avoid account enumeration.
			_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
			return Tokens{}, User{}, ErrInvalidCredentials
		}
		return Tokens{}, User{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)); err != nil {
		return Tokens{}, User{}, ErrInvalidCredentials
	}

	tokens, err := s.issueSessionTokens(ctx, stored.User, userAgent, ipAddress)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return tokens, stored.User, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent, ipAddress string) (Tokens, User, error) {
	tokenHash := hashToken(strings.TrimSpace(refreshToken))
	if tokenHash == "" {
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	session, err := s.repo.GetActiveSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, ErrRepositorySessionGone) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}

	user, err := s.repo.GetUserByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return Tokens{}, User{}, ErrUserNotFound
		}
		return Tokens{}, User{}, err
	}

	refreshSecret, err := generateRefreshToken()
	if err != nil {
		return Tokens{}, User{}, err
	}
	now := s.now()
	// Rotation is conditional on the presented hash: a replayed (already rotated)
	// refresh token cannot be used twice.
	rotated, err := s.repo.RotateSessionToken(ctx, session.ID, tokenHash, hashToken(refreshSecret), userAgent, ipAddress, now.Add(refreshTokenTTL), now)
	if err != nil {
		if errors.Is(err, ErrRepositorySessionGone) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}

	accessToken, err := signAccessToken(s.jwtSecret, user, rotated.ID, now)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return Tokens{AccessToken: accessToken, RefreshToken: refreshSecret}, user, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	tokenHash := hashToken(strings.TrimSpace(refreshToken))
	if tokenHash == "" {
		return ErrInvalidRefreshToken
	}
	err := s.repo.RevokeSessionByTokenHash(ctx, tokenHash, s.now())
	if err != nil && !errors.Is(err, ErrRepositorySessionGone) {
		return err
	}
	return nil
}

func (s *Service) Me(ctx context.Context, userID string) (User, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}
	return user, nil
}

// SessionActive implements middleware.SessionChecker.
func (s *Service) SessionActive(ctx context.Context, sessionID, userID string) (bool, error) {
	return s.repo.SessionActive(ctx, sessionID, userID)
}

// RequestPasswordReset sends a 6-digit code by e-mail. It never reveals whether
// the address is registered.
func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	normalized := NormalizeEmail(email)
	stored, err := s.repo.GetUserAuthByEmail(ctx, normalized)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return nil
		}
		return err
	}

	// Per-account cooldown: prevents flooding someone's inbox from many IPs.
	if last, err := s.repo.GetLatestPasswordReset(ctx, stored.User.ID); err == nil && s.now().Sub(last.CreatedAt) < resetCodeCooldown {
		return nil
	} else if err != nil && !errors.Is(err, ErrRepositoryNotFound) {
		return err
	}

	code, err := generateNumericCode(6)
	if err != nil {
		return err
	}
	if err := s.repo.CreatePasswordReset(ctx, stored.User.ID, s.resetCodeHash(stored.User.ID, code), s.now().Add(resetCodeTTL)); err != nil {
		return err
	}

	body := fmt.Sprintf("Your password reset code is %s.\nIt expires in %d minutes. If you did not request it, you can ignore this e-mail.", code, int(resetCodeTTL.Minutes()))
	if err := s.mailer.Send(ctx, normalized, "Your password reset code", body); err != nil {
		// Do not leak delivery failures to the caller (enumeration); log for operators.
		log.Printf(`{"event":"password_reset_mail_failed","error":%q}`, err.Error())
	}
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	stored, err := s.repo.GetUserAuthByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}

	reset, err := s.repo.GetLatestPasswordReset(ctx, stored.User.ID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	if reset.UsedAt != nil || s.now().After(reset.ExpiresAt) || reset.Attempts >= maxResetCodeAttempts {
		return ErrInvalidResetCode
	}
	if !hmac.Equal([]byte(reset.CodeHash), []byte(s.resetCodeHash(stored.User.ID, strings.TrimSpace(code)))) {
		if err := s.repo.IncrementPasswordResetAttempts(ctx, reset.ID); err != nil {
			return err
		}
		return ErrInvalidResetCode
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	// Updates the password, consumes the code and revokes every session atomically.
	return s.repo.CompletePasswordReset(ctx, stored.User.ID, reset.ID, string(hash), s.now())
}

func (s *Service) ChangePassword(ctx context.Context, userID, currentSessionID, currentPassword, newPassword string) error {
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	if err := s.verifyPassword(ctx, userID, currentPassword); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.UpdatePassword(ctx, userID, string(hash), currentSessionID, s.now())
}

// DeleteAccount permanently removes the user and every row that references them
// (profile, photos, swipes, matches, messages, notifications, sessions...).
func (s *Service) DeleteAccount(ctx context.Context, userID, password string) error {
	if err := s.verifyPassword(ctx, userID, password); err != nil {
		return err
	}

	var mediaKeys []string
	if s.cleaner != nil {
		keys, err := s.cleaner.CollectUserMedia(ctx, userID)
		if err != nil {
			return err
		}
		mediaKeys = keys
	}

	if err := s.repo.DeleteUser(ctx, userID); err != nil {
		return err
	}

	if s.cleaner != nil {
		s.cleaner.PurgeMedia(context.WithoutCancel(ctx), mediaKeys)
		s.cleaner.DisconnectUser(userID)
	}
	return nil
}

func (s *Service) verifyPassword(ctx context.Context, userID, password string) error {
	hash, err := s.repo.GetPasswordHash(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return ErrWrongPassword
	}
	return nil
}

func (s *Service) issueSessionTokens(ctx context.Context, user User, userAgent, ipAddress string) (Tokens, error) {
	refreshToken, err := generateRefreshToken()
	if err != nil {
		return Tokens{}, err
	}
	now := s.now()
	session, err := s.repo.CreateSession(ctx, user.ID, hashToken(refreshToken), userAgent, ipAddress, now.Add(refreshTokenTTL))
	if err != nil {
		return Tokens{}, err
	}
	accessToken, err := signAccessToken(s.jwtSecret, user, session.ID, now)
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

func (s *Service) resetCodeHash(userID, code string) string {
	mac := hmac.New(sha256.New, s.jwtSecret)
	mac.Write([]byte("password-reset:" + userID + ":" + code))
	return hex.EncodeToString(mac.Sum(nil))
}

// ValidatePassword enforces the password policy shared by register/reset/change.
func ValidatePassword(password string) error {
	if len([]rune(password)) < 8 || len(password) > maxPasswordBytes {
		return ErrWeakPassword
	}
	hasLetter, hasDigit := false, false
	for _, r := range password {
		switch {
		case r >= '0' && r <= '9':
			hasDigit = true
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r > 127:
			hasLetter = true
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

// ValidateEmail normalizes an address and checks it is a plain, well-formed
// addr-spec (no display name, a dotted domain, at most 254 bytes).
func ValidateEmail(email string) (string, error) {
	normalized := NormalizeEmail(email)
	if len(normalized) < 3 || len(normalized) > 254 {
		return "", ErrInvalidEmail
	}
	parsed, err := mail.ParseAddress(normalized)
	if err != nil || parsed.Address != normalized || parsed.Name != "" {
		return "", ErrInvalidEmail
	}
	at := strings.LastIndexByte(normalized, '@')
	if at < 1 || !strings.Contains(normalized[at+1:], ".") || strings.HasSuffix(normalized, ".") {
		return "", ErrInvalidEmail
	}
	return normalized, nil
}

func signAccessToken(secret []byte, user User, sessionID string, now time.Time) (string, error) {
	claims := AccessTokenClaims{
		UserID:    user.ID,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
}

func generateRefreshToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func generateNumericCode(digits int) (string, error) {
	var b strings.Builder
	for i := 0; i < digits; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		b.WriteByte(byte('0' + n.Int64()))
	}
	return b.String(), nil
}

func hashToken(token string) string {
	if token == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
