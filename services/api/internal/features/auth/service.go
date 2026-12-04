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

	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/ratelimit"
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
	ErrWeakPassword        = errors.New("weak password")
	ErrInvalidResetCode    = errors.New("invalid reset code")
	ErrAccountSuspended    = errors.New("account suspended")
	ErrInvalidEmail        = errors.New("invalid email")
	ErrTooManyAttempts     = errors.New("too many attempts for this account")
)

const (
	accessTokenTTL     = 15 * time.Minute
	refreshTokenTTL    = 30 * 24 * time.Hour
	resetCodeTTL       = 30 * time.Minute
	resetCodeCooldown  = time.Minute
	maxResetAttempts   = 5
	minPasswordLength  = 8
	maxPasswordLength  = 128
	defaultBcryptCost  = 12
	suspendedStatusKey = "suspended"
)

// dummyHash is compared against when the e-mail is unknown so that login
// timing does not reveal which addresses have an account.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("timing-equaliser-password"), defaultBcryptCost)

// Disconnector closes live realtime connections of a user.
type Disconnector interface {
	DisconnectUser(userID string)
}

type Service struct {
	repo       Repository
	jwtSecret  []byte
	mailer     mailer.Mailer
	store      storage.Store
	publisher  realtime.Publisher
	disconnect Disconnector
	bcryptCost int
	perAccount *ratelimit.Limiter
	now        func() time.Time
}

type Dependencies struct {
	Repo       Repository
	JWTSecret  []byte
	Mailer     mailer.Mailer
	Store      storage.Store
	Publisher  realtime.Publisher
	Disconnect Disconnector
	// BcryptCost defaults to 12; tests lower it to stay fast.
	BcryptCost int
	// PerAccount throttles credential guesses per e-mail address (whatever
	// the client IP). Nil disables it.
	PerAccount *ratelimit.Limiter
}

func NewService(deps Dependencies) *Service {
	cost := deps.BcryptCost
	if cost < bcrypt.MinCost {
		cost = defaultBcryptCost
	}
	return &Service{
		repo:       deps.Repo,
		jwtSecret:  deps.JWTSecret,
		mailer:     deps.Mailer,
		store:      deps.Store,
		publisher:  deps.Publisher,
		disconnect: deps.Disconnect,
		bcryptCost: cost,
		perAccount: deps.PerAccount,
		now:        time.Now,
	}
}

// ValidatePassword enforces the password policy: 8-128 characters with at
// least one letter and one digit.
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

func (s *Service) Register(ctx context.Context, email, password, userAgent, ipAddress string) (Tokens, User, error) {
	email = NormalizeEmail(email)
	if !ValidEmail(email) {
		return Tokens{}, User{}, ErrInvalidEmail
	}
	if err := ValidatePassword(password); err != nil {
		return Tokens{}, User{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return Tokens{}, User{}, err
	}

	user, err := s.repo.CreateUser(ctx, NormalizeEmail(email), string(hash))
	if err != nil {
		if errors.Is(err, ErrRepositoryEmailExists) {
			return Tokens{}, User{}, ErrEmailExists
		}
		return Tokens{}, User{}, err
	}

	tokens, err := s.issueSessionTokens(ctx, user.ID, userAgent, ipAddress)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return tokens, user, nil
}

func (s *Service) Login(ctx context.Context, email, password, userAgent, ipAddress string) (Tokens, User, error) {
	if err := s.allowAccountAttempt(NormalizeEmail(email)); err != nil {
		return Tokens{}, User{}, err
	}
	stored, err := s.repo.GetUserAuthByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
			return Tokens{}, User{}, ErrInvalidCredentials
		}
		return Tokens{}, User{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)); err != nil {
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	if stored.Status == suspendedStatusKey {
		return Tokens{}, User{}, ErrAccountSuspended
	}

	tokens, err := s.issueSessionTokens(ctx, stored.User.ID, userAgent, ipAddress)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return tokens, stored.User, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent, ipAddress string) (Tokens, User, error) {
	session, err := s.repo.GetActiveSessionByTokenHash(ctx, hashToken(refreshToken))
	if err != nil {
		if errors.Is(err, ErrRepositorySessionGone) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}

	user, err := s.repo.GetUserByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}

	refreshSecret, err := randomToken()
	if err != nil {
		return Tokens{}, User{}, err
	}
	rotated, err := s.repo.RotateSessionToken(ctx, session.ID, hashToken(refreshToken), hashToken(refreshSecret), userAgent, ipAddress, s.now().Add(refreshTokenTTL))
	if err != nil {
		if errors.Is(err, ErrRepositorySessionGone) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}

	accessToken, err := s.signAccessToken(user.ID, rotated.ID)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return Tokens{AccessToken: accessToken, RefreshToken: refreshSecret}, user, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	userID, err := s.repo.RevokeSessionByTokenHash(ctx, hashToken(refreshToken))
	if err != nil && !errors.Is(err, ErrRepositorySessionGone) {
		return err
	}
	if userID != "" {
		// Close live sockets now; other devices reconnect with their own session.
		s.disconnect.DisconnectUser(userID)
	}
	return nil
}

func (s *Service) Me(ctx context.Context, userID string) (User, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if errors.Is(err, ErrRepositoryNotFound) {
		return User{}, ErrUserNotFound
	}
	return user, err
}

func (s *Service) ValidateSession(ctx context.Context, userID, sessionID string) error {
	return s.repo.ValidateSession(ctx, userID, sessionID)
}

// ForgotPassword always succeeds from the caller's point of view so the
// endpoint cannot be used to discover registered e-mails.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	normalized := NormalizeEmail(email)
	stored, err := s.repo.GetUserAuthByEmail(ctx, normalized)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return nil
		}
		return err
	}

	recent, err := s.repo.RecentResetExists(ctx, stored.User.ID, s.now().Add(-resetCodeCooldown))
	if err != nil || recent {
		return err
	}

	code, err := randomDigits(6)
	if err != nil {
		return err
	}
	if err := s.repo.CreatePasswordReset(ctx, stored.User.ID, s.hashResetCode(stored.User.ID, code), s.now().Add(resetCodeTTL)); err != nil {
		return err
	}

	msg := mailer.Message{
		To:      normalized,
		Subject: "Lueur — votre code de réinitialisation",
		Body: fmt.Sprintf(
			"Bonjour,\n\nVotre code de réinitialisation est : %s\nIl expire dans 30 minutes.\n\nSi vous n'êtes pas à l'origine de cette demande, ignorez ce message.",
			code,
		),
	}
	// Delivered in the background so the response time does not reveal
	// whether the address has an account.
	go func() {
		sendCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := s.mailer.Send(sendCtx, msg); err != nil {
			log.Printf(`{"event":"password_reset_mail_failed","error":%q}`, err.Error())
		}
	}()
	return nil
}

// ResetPassword checks the code (max 5 attempts), sets the new password,
// revokes every session and opens a fresh one.
func (s *Service) ResetPassword(ctx context.Context, email, code, password, userAgent, ipAddress string) (Tokens, User, error) {
	if err := ValidatePassword(password); err != nil {
		return Tokens{}, User{}, err
	}
	if err := s.allowAccountAttempt(NormalizeEmail(email)); err != nil {
		return Tokens{}, User{}, err
	}
	stored, err := s.repo.GetUserAuthByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return Tokens{}, User{}, ErrInvalidResetCode
		}
		return Tokens{}, User{}, err
	}

	// The attempt is reserved atomically *before* comparing, so parallel
	// guesses can never exceed maxResetAttempts per code.
	reset, err := s.repo.ReserveResetAttempt(ctx, stored.User.ID, maxResetAttempts)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return Tokens{}, User{}, ErrInvalidResetCode
		}
		return Tokens{}, User{}, err
	}
	if !hmac.Equal([]byte(reset.CodeHash), []byte(s.hashResetCode(stored.User.ID, code))) {
		return Tokens{}, User{}, ErrInvalidResetCode
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return Tokens{}, User{}, err
	}
	if err := s.repo.CompletePasswordReset(ctx, stored.User.ID, reset.ID, string(hash)); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return Tokens{}, User{}, ErrInvalidResetCode
		}
		return Tokens{}, User{}, err
	}
	s.disconnect.DisconnectUser(stored.User.ID)

	if stored.Status == suspendedStatusKey {
		return Tokens{}, User{}, ErrAccountSuspended
	}
	tokens, err := s.issueSessionTokens(ctx, stored.User.ID, userAgent, ipAddress)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return tokens, stored.User, nil
}

// DeleteAccount permanently removes the account after re-checking the
// password, then purges stored photos and tells matched users.
func (s *Service) DeleteAccount(ctx context.Context, userID, password string) error {
	stored, err := s.repo.GetUserAuthByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)); err != nil {
		return ErrInvalidCredentials
	}

	footprint, err := s.repo.AccountFootprint(ctx, userID)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteUser(ctx, userID); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	for _, key := range footprint.PhotoKeys {
		if err := s.store.Delete(ctx, key); err != nil {
			log.Printf(`{"event":"photo_purge_failed","key":%q,"error":%q}`, key, err.Error())
		}
	}
	for _, peerID := range footprint.PeerIDs {
		s.publisher.Publish(peerID, realtime.Event{Type: realtime.EventMatchRemoved, Data: map[string]string{"userId": userID}})
	}
	s.disconnect.DisconnectUser(userID)
	return nil
}

func (s *Service) issueSessionTokens(ctx context.Context, userID, userAgent, ipAddress string) (Tokens, error) {
	refreshToken, err := randomToken()
	if err != nil {
		return Tokens{}, err
	}
	session, err := s.repo.CreateSession(ctx, userID, hashToken(refreshToken), userAgent, ipAddress, s.now().Add(refreshTokenTTL))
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
	now := s.now()
	claims := AccessTokenClaims{
		UserID:    userID,
		SessionID: sessionID,
		Type:      middleware.AccessTokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
}

func (s *Service) hashResetCode(userID, code string) string {
	mac := hmac.New(sha256.New, s.jwtSecret)
	mac.Write([]byte("password-reset:" + userID + ":" + code))
	return hex.EncodeToString(mac.Sum(nil))
}

func randomToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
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
	sum := sha256.Sum256([]byte(strings.TrimSpace(token)))
	return hex.EncodeToString(sum[:])
}

// ValidEmail accepts a single, already normalised "local@domain" address.
func ValidEmail(email string) bool {
	if len(email) < 3 || len(email) > 254 {
		return false
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || addr.Name != "" {
		return false
	}
	at := strings.LastIndex(email, "@")
	return at > 0 && strings.Contains(email[at+1:], ".")
}

// allowAccountAttempt applies the per-account limiter (login, recovery).
func (s *Service) allowAccountAttempt(email string) error {
	if s.perAccount == nil {
		return nil
	}
	if ok, _ := s.perAccount.Allow("account:" + email); !ok {
		return ErrTooManyAttempts
	}
	return nil
}

// NormalizeEmail trims and lower-cases an e-mail address.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
