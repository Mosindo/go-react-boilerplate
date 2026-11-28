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
	netmail "net/mail"
	"strings"
	"time"

	"example.com/api/internal/platform/mailer"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailExists          = errors.New("email already exists")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrInvalidRefreshToken  = errors.New("invalid refresh token")
	ErrUserNotFound         = errors.New("user not found")
	ErrInvalidResetCode     = errors.New("invalid or expired reset code")
	ErrRecoveryUnavailable  = errors.New("account recovery unavailable")
	ErrWeakPassword         = errors.New("password must contain at least one letter and one digit")
	ErrSamePassword         = errors.New("new password must differ from the current one")
	ErrTooManyResetRequests = errors.New("too many reset requests")
	ErrInvalidEmail         = errors.New("invalid email address")
)

const (
	accessTokenTTL      = 15 * time.Minute
	refreshTokenTTL     = 30 * 24 * time.Hour
	resetCodeTTL        = 15 * time.Minute
	maxResetAttempts    = 5
	maxResetCodesPerDay = 5
)

// MediaRemover deletes stored binary objects (photos) on account deletion.
type MediaRemover interface {
	Delete(ctx context.Context, key string) error
}

// Disconnector closes live realtime connections.
type Disconnector interface {
	Disconnect(userID string)
	DisconnectSession(sessionID string)
	DisconnectOtherSessions(userID, keepSessionID string)
}

type Service struct {
	repo         Repository
	jwtSecret    []byte
	mailer       mailer.Mailer
	media        MediaRemover
	disconnector Disconnector
	dummyHash    []byte
	// background runs fire-and-forget work; tests replace it to run inline.
	background func(func())
}

type Options struct {
	Mailer       mailer.Mailer
	Media        MediaRemover
	Disconnector Disconnector
	// Background runs fire-and-forget work (default: a goroutine).
	Background func(func())
}

func NewService(repo Repository, jwtSecret []byte, opts Options) *Service {
	if opts.Mailer == nil {
		opts.Mailer = mailer.Disabled{}
	}
	if opts.Background == nil {
		opts.Background = func(f func()) { go f() }
	}
	// Used to keep login timing identical for unknown e-mails.
	dummy, _ := bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), bcrypt.DefaultCost)
	return &Service{
		repo:         repo,
		jwtSecret:    jwtSecret,
		mailer:       opts.Mailer,
		media:        opts.Media,
		disconnector: opts.Disconnector,
		dummyHash:    dummy,
		background:   opts.Background,
	}
}

func (s *Service) Register(ctx context.Context, email, password, userAgent, ipAddress string) (Tokens, User, error) {
	email = NormalizeEmail(email)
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

	created, err := s.repo.CreateUser(ctx, NormalizeEmail(email), string(hash))
	if err != nil {
		if errors.Is(err, ErrRepositoryEmailExists) {
			return Tokens{}, User{}, ErrEmailExists
		}
		return Tokens{}, User{}, err
	}

	user := toUser(created)
	tokens, err := s.issueSessionTokens(ctx, user, userAgent, ipAddress)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return tokens, user, nil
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
	tokens, err := s.issueSessionTokens(ctx, user, userAgent, ipAddress)
	if err != nil {
		return Tokens{}, User{}, err
	}
	_ = s.repo.TouchLastActive(ctx, user.ID)
	return tokens, user, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent, ipAddress string) (Tokens, User, error) {
	tokenHash := hashSecret(strings.TrimSpace(refreshToken))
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
	rotated, err := s.repo.RotateSessionToken(ctx, session.ID, tokenHash, hashSecret(nextRefresh), userAgent, ipAddress, time.Now().Add(refreshTokenTTL))
	if err != nil {
		if errors.Is(err, ErrRepositorySessionGone) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}

	user := toUser(stored)
	accessToken, err := signAccessToken(s.jwtSecret, user.ID, rotated.ID)
	if err != nil {
		return Tokens{}, User{}, err
	}
	_ = s.repo.TouchLastActive(ctx, user.ID)
	return Tokens{AccessToken: accessToken, RefreshToken: nextRefresh}, user, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	tokenHash := hashSecret(strings.TrimSpace(refreshToken))
	if tokenHash == "" {
		return ErrInvalidRefreshToken
	}
	sessionID, err := s.repo.RevokeSessionByTokenHash(ctx, tokenHash)
	if err != nil && !errors.Is(err, ErrRepositorySessionGone) {
		return err
	}
	if sessionID != "" && s.disconnector != nil {
		s.disconnector.DisconnectSession(sessionID)
	}
	return nil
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

// SessionActive implements middleware.SessionValidator.
func (s *Service) SessionActive(ctx context.Context, sessionID, userID string) (bool, error) {
	return s.repo.SessionActive(ctx, sessionID, userID)
}

// ForgotPassword e-mails a 6-digit recovery code. It never reveals whether
// the address has an account: unknown e-mails return nil as well.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	if _, disabled := s.mailer.(mailer.Disabled); disabled {
		return ErrRecoveryUnavailable
	}
	stored, err := s.repo.GetUserByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return nil
		}
		return err
	}
	// Code creation and delivery happen in the background so the response
	// time does not reveal whether the account exists.
	s.background(func() { s.sendResetCode(stored) })
	return nil
}

func (s *Service) sendResetCode(stored StoredUser) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	recent, err := s.repo.CountRecentResetCodes(ctx, stored.ID, time.Now().Add(-24*time.Hour))
	if err != nil || recent >= maxResetCodesPerDay {
		// Quota reached: silently ignored (mail bombing and enumeration).
		return
	}
	code, err := randomDigits(6)
	if err != nil {
		return
	}
	if err := s.repo.CreateResetCode(ctx, stored.ID, hashSecret(stored.ID+":"+code), time.Now().Add(resetCodeTTL)); err != nil {
		log.Printf(`{"event":"reset_code_error","error":%q}`, err.Error())
		return
	}
	body := fmt.Sprintf("Bonjour,\n\nVoici votre code de récupération Braise : %s\nIl expire dans 15 minutes.\n\nSi vous n'êtes pas à l'origine de cette demande, ignorez ce message.", code)
	if err := s.mailer.Send(ctx, stored.Email, "Votre code de récupération Braise", body); err != nil {
		log.Printf(`{"event":"mail_error","error":%q}`, err.Error())
	}
}

// ResetPassword validates a recovery code, sets the new password and revokes
// every existing session.
func (s *Service) ResetPassword(ctx context.Context, email, code, password string) error {
	if err := ValidatePassword(password); err != nil {
		return err
	}
	stored, err := s.repo.GetUserByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	reset, err := s.repo.ClaimResetAttempt(ctx, stored.ID, maxResetAttempts)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	expected := hashSecret(stored.ID + ":" + strings.TrimSpace(code))
	if subtle.ConstantTimeCompare([]byte(expected), []byte(reset.CodeHash)) != 1 {
		return ErrInvalidResetCode
	}
	if err := s.repo.ConsumeResetCode(ctx, reset.ID); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.UpdatePassword(ctx, stored.ID, string(hash)); err != nil {
		return err
	}
	if err := s.repo.RevokeUserSessions(ctx, stored.ID, ""); err != nil {
		return err
	}
	if s.disconnector != nil {
		s.disconnector.Disconnect(stored.ID)
	}
	return nil
}

// ChangePassword requires the current password and revokes other sessions.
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
	if current == next {
		return ErrSamePassword
	}
	if err := ValidatePassword(next); err != nil {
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
	if s.disconnector != nil {
		s.disconnector.DisconnectOtherSessions(userID, sessionID)
	}
	return nil
}

// DeleteAccount permanently removes the user and all associated data
// (profile, photos, swipes, matches, conversations, messages, blocks,
// notifications, sessions). The password is required as confirmation.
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
	keys, err := s.repo.DeleteUser(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if s.media != nil {
		for _, key := range keys {
			if err := s.media.Delete(ctx, key); err != nil {
				log.Printf(`{"event":"media_delete_error","key":%q,"error":%q}`, key, err.Error())
			}
		}
	}
	if s.disconnector != nil {
		s.disconnector.Disconnect(userID)
	}
	return nil
}

func (s *Service) issueSessionTokens(ctx context.Context, user User, userAgent, ipAddress string) (Tokens, error) {
	refreshToken, err := randomToken()
	if err != nil {
		return Tokens{}, err
	}
	session, err := s.repo.CreateSession(ctx, user.ID, hashSecret(refreshToken), userAgent, ipAddress, time.Now().Add(refreshTokenTTL))
	if err != nil {
		return Tokens{}, err
	}
	accessToken, err := signAccessToken(s.jwtSecret, user.ID, session.ID)
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

// ValidatePassword enforces a minimal password policy (length is enforced by
// request binding as well).
func ValidatePassword(password string) error {
	if len(password) < 8 || len(password) > 128 {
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

func signAccessToken(secret []byte, userID, sessionID string) (string, error) {
	now := time.Now()
	claims := AccessTokenClaims{
		UserID:    userID,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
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

func hashSecret(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// ValidEmail checks a normalised address (single bare address, dotted domain).
func ValidEmail(email string) bool {
	if len(email) < 3 || len(email) > 254 {
		return false
	}
	addr, err := netmail.ParseAddress(email)
	if err != nil || addr.Address != email || addr.Name != "" {
		return false
	}
	at := strings.LastIndex(email, "@")
	return at > 0 && strings.Contains(email[at+1:], ".") && !strings.HasSuffix(email, ".")
}

// NormalizeEmail trims and lower-cases an e-mail address.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func toUser(stored StoredUser) User {
	return User{ID: stored.ID, Email: stored.Email, CreatedAt: stored.CreatedAt}
}
