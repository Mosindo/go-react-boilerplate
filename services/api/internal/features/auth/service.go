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

	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailExists         = errors.New("email already exists")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidResetCode    = errors.New("invalid or expired reset code")
	ErrWeakPassword        = errors.New("password must be 8 to 72 bytes and contain a letter and a digit")
	ErrInvalidEmail        = errors.New("please enter a valid email address")
)

const (
	accessTokenTTL    = 15 * time.Minute
	refreshTokenTTL   = 30 * 24 * time.Hour
	resetCodeTTL      = 30 * time.Minute
	resetCodeLength   = 8
	maxResetAttempts  = 5
	resetCodeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
)

// dummyHash keeps login timing identical whether or not the email exists.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("lueur-timing-equalizer"), bcrypt.DefaultCost)

// Disconnector closes a user's realtime connections.
type Disconnector interface {
	DisconnectUser(ctx context.Context, userID string)
}

type Options struct {
	JWTSecret     []byte
	Mailer        mailer.Mailer
	Store         storage.Store
	Publisher     realtime.Publisher
	Disconnector  Disconnector
	ExposeDevCode bool // development only: return reset codes when no mailer is configured
}

type Service struct {
	repo Repository
	opts Options
}

func NewService(repo Repository, opts Options) *Service {
	return &Service{repo: repo, opts: opts}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidEmail reports whether an already-normalized email is a plain address.
func ValidEmail(email string) bool {
	if len(email) < 3 || len(email) > 254 {
		return false
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || addr.Name != "" {
		return false
	}
	at := strings.LastIndex(email, "@")
	return at > 0 && strings.Contains(email[at+1:], ".") && !strings.HasSuffix(email, ".")
}

// ValidatePassword enforces the password policy (bcrypt only uses 72 bytes).
func ValidatePassword(password string) error {
	if len(password) < 8 || len(password) > 72 {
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

func (s *Service) Register(ctx context.Context, email, password, userAgent, ipAddress string) (Tokens, User, error) {
	email = normalizeEmail(email)
	if !ValidEmail(email) {
		return Tokens{}, User{}, ErrInvalidEmail
	}
	if err := ValidatePassword(password); err != nil {
		return Tokens{}, User{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return Tokens{}, User{}, err
	}
	user, err := s.repo.CreateUser(ctx, email, string(hash))
	if err != nil {
		if errors.Is(err, ErrRepositoryEmailExists) {
			return Tokens{}, User{}, ErrEmailExists
		}
		return Tokens{}, User{}, err
	}
	tokens, err := s.issueSession(ctx, user.ID, userAgent, ipAddress)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return tokens, user, nil
}

func (s *Service) Login(ctx context.Context, email, password, userAgent, ipAddress string) (Tokens, User, error) {
	userID, hash, err := s.repo.GetPasswordHashByEmail(ctx, normalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
			return Tokens{}, User{}, ErrInvalidCredentials
		}
		return Tokens{}, User{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return Tokens{}, User{}, err
	}
	tokens, err := s.issueSession(ctx, user.ID, userAgent, ipAddress)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return tokens, user, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent, ipAddress string) (Tokens, User, error) {
	nextSecret, err := generateRefreshToken()
	if err != nil {
		return Tokens{}, User{}, err
	}
	session, err := s.repo.RotateSession(ctx, hashToken(strings.TrimSpace(refreshToken)), hashToken(nextSecret), userAgent, ipAddress, time.Now().Add(refreshTokenTTL))
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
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
	accessToken, err := signAccessToken(s.opts.JWTSecret, user.ID, session.ID)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return Tokens{AccessToken: accessToken, RefreshToken: nextSecret}, user, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	err := s.repo.RevokeSessionByTokenHash(ctx, hashToken(strings.TrimSpace(refreshToken)))
	if errors.Is(err, ErrRepositoryNotFound) {
		return nil // logging out twice is not an error
	}
	return err
}

func (s *Service) Me(ctx context.Context, userID string) (User, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if errors.Is(err, ErrRepositoryNotFound) {
		return User{}, ErrUserNotFound
	}
	return user, err
}

// SessionActive implements middleware.SessionChecker.
func (s *Service) SessionActive(ctx context.Context, sessionID, userID string) (bool, error) {
	return s.repo.SessionActive(ctx, sessionID, userID)
}

// ForgotPassword creates a reset code and emails it. It never reveals whether
// the email exists. The returned code is non-empty only in development mode
// without a configured mailer.
func (s *Service) ForgotPassword(ctx context.Context, email string) (string, error) {
	normalized := normalizeEmail(email)
	userID, _, err := s.repo.GetPasswordHashByEmail(ctx, normalized)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return "", nil
		}
		return "", err
	}
	code, err := generateResetCode()
	if err != nil {
		return "", err
	}
	if err := s.repo.CreatePasswordReset(ctx, userID, s.hashResetCode(code), time.Now().Add(resetCodeTTL)); err != nil {
		return "", err
	}
	body := fmt.Sprintf("Your Lueur password reset code is %s.\n\nIt expires in 30 minutes. If you did not ask for it, you can ignore this email.", code)
	if s.opts.Mailer != nil {
		if err := s.opts.Mailer.Send(ctx, normalized, "Your Lueur reset code", body); err != nil {
			log.Printf(`{"event":"mail_error","error":%q}`, err.Error())
		}
	}
	if s.opts.ExposeDevCode && (s.opts.Mailer == nil || !s.opts.Mailer.Configured()) {
		return code, nil
	}
	return "", nil
}

func (s *Service) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	userID, _, err := s.repo.GetPasswordHashByEmail(ctx, normalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	reset, err := s.repo.GetActivePasswordReset(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	if reset.Attempts >= maxResetAttempts {
		return ErrInvalidResetCode
	}
	normalizedCode := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), " ", ""))
	if !hmac.Equal([]byte(reset.CodeHash), []byte(s.hashResetCode(normalizedCode))) {
		if err := s.repo.IncrementResetAttempts(ctx, reset.ID); err != nil {
			return err
		}
		return ErrInvalidResetCode
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.CompletePasswordReset(ctx, userID, reset.ID, string(hash)); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	if s.opts.Disconnector != nil {
		s.opts.Disconnector.DisconnectUser(ctx, userID)
	}
	return nil
}

// DeleteAccount permanently deletes the user and every associated record and file.
func (s *Service) DeleteAccount(ctx context.Context, userID, password string) error {
	hash, err := s.repo.GetPasswordHashByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return ErrInvalidCredentials
	}
	deleted, err := s.repo.DeleteUser(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if s.opts.Store != nil {
		for _, key := range deleted.PhotoKeys {
			if err := s.opts.Store.Delete(ctx, key); err != nil {
				log.Printf(`{"event":"photo_cleanup_error","error":%q}`, err.Error())
			}
		}
	}
	if s.opts.Publisher != nil {
		for matchID, otherID := range deleted.MatchedUsers {
			s.opts.Publisher.Publish(ctx, []string{otherID}, "match.removed", map[string]string{"matchId": matchID})
		}
	}
	if s.opts.Disconnector != nil {
		s.opts.Disconnector.DisconnectUser(ctx, userID)
	}
	return nil
}

func (s *Service) issueSession(ctx context.Context, userID, userAgent, ipAddress string) (Tokens, error) {
	refreshToken, err := generateRefreshToken()
	if err != nil {
		return Tokens{}, err
	}
	session, err := s.repo.CreateSession(ctx, userID, hashToken(refreshToken), userAgent, ipAddress, time.Now().Add(refreshTokenTTL))
	if err != nil {
		return Tokens{}, err
	}
	accessToken, err := signAccessToken(s.opts.JWTSecret, userID, session.ID)
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

func signAccessToken(secret []byte, userID, sessionID string) (string, error) {
	now := time.Now()
	claims := accessTokenClaims{
		UserID:    userID,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
}

func generateRefreshToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func generateResetCode() (string, error) {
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

func (s *Service) hashResetCode(code string) string {
	mac := hmac.New(sha256.New, s.opts.JWTSecret)
	mac.Write([]byte("lueur/password-reset/v1:" + code))
	return hex.EncodeToString(mac.Sum(nil))
}
