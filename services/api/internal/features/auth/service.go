package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log"
	"math/big"
	"net/mail"
	"strings"
	"time"
	"unicode"

	"example.com/api/internal/platform/authn"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/realtime"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailExists         = errors.New("email already exists")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrWeakPassword        = errors.New("password too weak")
	ErrInvalidResetCode    = errors.New("invalid or expired code")
	ErrInvalidEmail        = errors.New("invalid email")
	ErrWrongPassword       = errors.New("wrong password")
)

const (
	AccessTokenTTL   = 15 * time.Minute
	RefreshTokenTTL  = 30 * 24 * time.Hour
	ResetCodeTTL     = 30 * time.Minute
	MaxResetAttempts = 5
	resetCodeLength  = 8
	resetAlphabet    = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

// ObjectRemover deletes stored files (photos) after account deletion.
type ObjectRemover interface {
	Delete(key string) error
}

// Realtime closes connections of a deleted account and tells former matches
// that the conversation is gone.
type Realtime interface {
	realtime.Publisher
	Disconnect(userID string)
	DisconnectSession(sessionID string)
}

type Service struct {
	repo       Repository
	jwtSecret  []byte
	mailer     mailer.Mailer
	objects    ObjectRemover
	realtime   Realtime
	bcryptCost int
	dummyHash  []byte
	now        func() time.Time
}

func NewService(repo Repository, jwtSecret []byte, m mailer.Mailer, objects ObjectRemover, rt Realtime) *Service {
	s := &Service{
		repo:       repo,
		jwtSecret:  jwtSecret,
		mailer:     m,
		objects:    objects,
		realtime:   rt,
		bcryptCost: 12,
		now:        time.Now,
	}
	s.dummyHash, _ = bcrypt.GenerateFromPassword([]byte("timing-equaliser"), s.bcryptCost)
	return s
}

// WithBcryptCost lowers hashing cost (tests only).
func (s *Service) WithBcryptCost(cost int) *Service {
	s.bcryptCost = cost
	s.dummyHash, _ = bcrypt.GenerateFromPassword([]byte("timing-equaliser"), cost)
	return s
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidateEmail checks an already normalised address.
func ValidateEmail(email string) error {
	if len(email) < 3 || len(email) > 254 {
		return ErrInvalidEmail
	}
	for i := 0; i < len(email); i++ {
		// ASCII only: keeps normalisation identical in Go and PostgreSQL.
		if email[i] > 0x7e || email[i] < 0x21 {
			return ErrInvalidEmail
		}
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || addr.Name != "" {
		return ErrInvalidEmail
	}
	at := strings.LastIndex(email, "@")
	if at < 1 || !strings.Contains(email[at+1:], ".") || strings.ContainsAny(email, " <>\"\\") {
		return ErrInvalidEmail
	}
	return nil
}

// ValidatePassword requires 8 characters (72 bytes max, the bcrypt limit)
// with at least one letter and one digit.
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

func (s *Service) Register(ctx context.Context, email, password, userAgent, ip string) (Tokens, User, error) {
	normalized := NormalizeEmail(email)
	if err := ValidateEmail(normalized); err != nil {
		return Tokens{}, User{}, err
	}
	if err := ValidatePassword(password); err != nil {
		return Tokens{}, User{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return Tokens{}, User{}, err
	}
	user, err := s.repo.CreateUser(ctx, normalized, string(hash))
	if errors.Is(err, errRepoEmailExists) {
		return Tokens{}, User{}, ErrEmailExists
	}
	if err != nil {
		return Tokens{}, User{}, err
	}
	tokens, err := s.issue(ctx, user.ID, userAgent, ip)
	return tokens, user, err
}

func (s *Service) Login(ctx context.Context, email, password, userAgent, ip string) (Tokens, User, error) {
	stored, err := s.repo.GetUserByEmail(ctx, NormalizeEmail(email))
	if errors.Is(err, errRepoNotFound) {
		// Spend the same time as a real check to avoid account enumeration.
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	if err != nil {
		return Tokens{}, User{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)) != nil {
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	tokens, err := s.issue(ctx, stored.User.ID, userAgent, ip)
	return tokens, stored.User, err
}

func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent, ip string) (Tokens, User, error) {
	hash := hashToken(refreshToken)
	if hash == "" {
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	next, err := generateToken()
	if err != nil {
		return Tokens{}, User{}, err
	}
	session, err := s.repo.RotateSession(ctx, hash, hashToken(next), userAgent, ip, s.now().Add(RefreshTokenTTL))
	if errors.Is(err, errRepoNotFound) {
		// A previously rotated token being replayed means it leaked: end that session.
		if revoked, rerr := s.repo.RevokeReusedSession(ctx, hash); rerr == nil && revoked != "" {
			s.realtime.DisconnectSession(revoked)
		}
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	if err != nil {
		return Tokens{}, User{}, err
	}
	stored, err := s.repo.GetUserByID(ctx, session.UserID)
	if err != nil {
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	access, err := authn.Sign(s.jwtSecret, session.UserID, session.ID, AccessTokenTTL, s.now())
	if err != nil {
		return Tokens{}, User{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: next}, stored.User, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	hash := hashToken(refreshToken)
	if hash == "" {
		return ErrInvalidRefreshToken
	}
	sessionID, err := s.repo.RevokeSession(ctx, hash)
	if err != nil {
		return err
	}
	if sessionID != "" {
		s.realtime.DisconnectSession(sessionID)
	}
	return nil
}

// ForgotPassword always succeeds from the caller's point of view so that it
// cannot be used to discover which e-mails have an account.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	stored, err := s.repo.GetUserByEmail(ctx, NormalizeEmail(email))
	if errors.Is(err, errRepoNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	code, err := generateResetCode()
	if err != nil {
		return err
	}
	if err := s.repo.CreateResetCode(ctx, stored.User.ID, hashResetCode(stored.User.ID, code), s.now().Add(ResetCodeTTL)); err != nil {
		return err
	}
	body := "Bonjour,\n\nVoici votre code de récupération Lueur : " + code +
		"\n\nIl est valable 30 minutes. Si vous n'êtes pas à l'origine de cette demande, ignorez ce message.\n"
	if err := s.mailer.Send(ctx, stored.User.Email, "Votre code de récupération Lueur", body); err != nil {
		log.Printf(`{"event":"password_reset_mail_failed","error":%q}`, err.Error())
	}
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	stored, err := s.repo.GetUserByEmail(ctx, NormalizeEmail(email))
	if errors.Is(err, errRepoNotFound) {
		return ErrInvalidResetCode
	}
	if err != nil {
		return err
	}
	active, err := s.repo.ActiveResetCode(ctx, stored.User.ID)
	if errors.Is(err, errRepoNotFound) {
		return ErrInvalidResetCode
	}
	if err != nil {
		return err
	}
	// Consume one attempt atomically before comparing, so parallel guesses
	// cannot exceed the budget.
	allowed, err := s.repo.ConsumeResetAttempt(ctx, active.ID, MaxResetAttempts)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrInvalidResetCode
	}
	candidate := hashResetCode(stored.User.ID, NormalizeResetCode(code))
	if !hmac.Equal([]byte(candidate), []byte(active.CodeHash)) {
		return ErrInvalidResetCode
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), s.bcryptCost)
	if err != nil {
		return err
	}
	if err := s.repo.ResetPassword(ctx, stored.User.ID, active.ID, string(hash)); err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	s.realtime.Disconnect(stored.User.ID)
	return nil
}

// DeleteAccount permanently removes the account after re-checking the password.
func (s *Service) DeleteAccount(ctx context.Context, userID, password string) error {
	stored, err := s.repo.GetUserByID(ctx, userID)
	if errors.Is(err, errRepoNotFound) {
		return ErrInvalidCredentials
	}
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)) != nil {
		return ErrWrongPassword
	}
	deleted, err := s.repo.DeleteUser(ctx, userID)
	if err != nil {
		return err
	}
	for _, m := range deleted.Matches {
		s.realtime.Publish(m.OtherID, realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": m.ID}})
	}
	for _, key := range deleted.PhotoKeys {
		if err := s.objects.Delete(key); err != nil {
			log.Printf(`{"event":"account_delete_photo_failed","error":%q}`, err.Error())
		}
	}
	s.realtime.Disconnect(userID)
	return nil
}

func (s *Service) issue(ctx context.Context, userID, userAgent, ip string) (Tokens, error) {
	refresh, err := generateToken()
	if err != nil {
		return Tokens{}, err
	}
	session, err := s.repo.CreateSession(ctx, userID, hashToken(refresh), userAgent, ip, s.now().Add(RefreshTokenTTL))
	if err != nil {
		return Tokens{}, err
	}
	access, err := authn.Sign(s.jwtSecret, userID, session.ID, AccessTokenTTL, s.now())
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: refresh}, nil
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func generateResetCode() (string, error) {
	var b strings.Builder
	max := big.NewInt(int64(len(resetAlphabet)))
	for i := 0; i < resetCodeLength; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b.WriteByte(resetAlphabet[n.Int64()])
	}
	return b.String(), nil
}

// NormalizeResetCode makes codes forgiving to type: case, spaces and dashes are ignored.
func NormalizeResetCode(code string) string {
	return strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' {
			return -1
		}
		return unicode.ToUpper(r)
	}, strings.TrimSpace(code))
}

func hashResetCode(userID, code string) string {
	sum := sha256.Sum256([]byte(userID + ":" + code))
	return hex.EncodeToString(sum[:])
}
