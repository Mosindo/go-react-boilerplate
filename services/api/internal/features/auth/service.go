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

	"example.com/api/internal/platform/authtoken"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailExists         = errors.New("email already exists")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrInvalidResetCode    = errors.New("invalid or expired reset code")
	ErrUserNotFound        = errors.New("user not found")
)

const (
	refreshTokenTTL  = 30 * 24 * time.Hour
	resetCodeTTL     = 15 * time.Minute
	maxResetAttempts = 5
	bcryptCost       = 12
)

// dummyHash is compared against when an email is unknown so login timing does
// not reveal whether an account exists.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("timing-equalizer-password-1"), bcryptCost)

type Service struct {
	repo      Repository
	jwtSecret []byte
	mailer    mailer.Mailer
	store     storage.Store
	publisher realtime.Publisher
	now       func() time.Time
}

func NewService(repo Repository, jwtSecret []byte, m mailer.Mailer, store storage.Store, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret, mailer: m, store: store, publisher: publisher, now: time.Now}
}

// NormalizeEmail trims and lowercases an email address.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateEmail(email string) error {
	if email == "" || len(email) > 254 {
		return httpx.NewValidationError("email", "invalid")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(email[strings.LastIndex(email, "@")+1:], ".") {
		return httpx.NewValidationError("email", "invalid")
	}
	return nil
}

// ValidatePassword enforces the password policy.
func ValidatePassword(field, password string) error {
	if len(password) < 8 || len(password) > 128 {
		return httpx.NewValidationError(field, "must be 8 to 128 characters")
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return httpx.NewValidationError(field, "must contain a letter and a digit")
	}
	return nil
}

func (s *Service) Register(ctx context.Context, req RegisterRequest, userAgent, ip string) (Tokens, User, error) {
	email := NormalizeEmail(req.Email)
	fields := map[string]string{}
	if err := validateEmail(email); err != nil {
		fields["email"] = "invalid"
	}
	if err := ValidatePassword("password", req.Password); err != nil {
		var vErr *httpx.ValidationError
		if errors.As(err, &vErr) {
			fields["password"] = vErr.Fields["password"]
		}
	}
	if !req.AcceptTerms {
		fields["acceptTerms"] = "required"
	}
	if len(fields) > 0 {
		return Tokens{}, User{}, &httpx.ValidationError{Fields: fields}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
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
	tokens, err := s.issueSession(ctx, created.ID, userAgent, ip)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return tokens, created, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest, userAgent, ip string) (Tokens, User, error) {
	email := NormalizeEmail(req.Email)
	if email == "" || req.Password == "" || len(req.Password) > 128 {
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	userID, hash, err := s.repo.GetPasswordHashByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
			return Tokens{}, User{}, ErrInvalidCredentials
		}
		return Tokens{}, User{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	user, err := s.Me(ctx, userID)
	if err != nil {
		return Tokens{}, User{}, err
	}
	tokens, err := s.issueSession(ctx, userID, userAgent, ip)
	if err != nil {
		return Tokens{}, User{}, err
	}
	_ = s.repo.TouchActivity(ctx, userID)
	return tokens, user, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent, ip string) (Tokens, User, error) {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" || len(refreshToken) > 512 {
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	currentHash := hashToken(refreshToken)
	session, err := s.repo.GetActiveSessionByTokenHash(ctx, currentHash)
	if err != nil {
		if errors.Is(err, ErrRepositorySessionGone) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}
	user, err := s.Me(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}

	next, err := randomToken()
	if err != nil {
		return Tokens{}, User{}, err
	}
	if err := s.repo.RotateSessionToken(ctx, session.ID, currentHash, hashToken(next), userAgent, ip, s.now().Add(refreshTokenTTL)); err != nil {
		if errors.Is(err, ErrRepositorySessionGone) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}
	access, err := authtoken.Issue(s.jwtSecret, session.UserID, session.ID, s.now())
	if err != nil {
		return Tokens{}, User{}, err
	}
	_ = s.repo.TouchActivity(ctx, session.UserID)
	return Tokens{AccessToken: access, RefreshToken: next}, user, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" || len(refreshToken) > 512 {
		return ErrInvalidRefreshToken
	}
	if err := s.repo.RevokeSessionByTokenHash(ctx, hashToken(refreshToken)); err != nil {
		if errors.Is(err, ErrRepositorySessionGone) {
			return ErrInvalidRefreshToken
		}
		return err
	}
	return nil
}

func (s *Service) Me(ctx context.Context, userID string) (User, error) {
	u, err := s.repo.GetUser(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}
	return u, nil
}

// ForgotPassword sends a reset code when the account exists. It never reveals
// whether the email is registered.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	email = NormalizeEmail(email)
	if validateEmail(email) != nil {
		return nil
	}
	userID, _, err := s.repo.GetPasswordHashByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return nil
		}
		return err
	}
	code, err := randomDigits(6)
	if err != nil {
		return err
	}
	if err := s.repo.CreateResetCode(ctx, userID, s.hashResetCode(userID, code), s.now().Add(resetCodeTTL)); err != nil {
		return err
	}
	body := fmt.Sprintf("Bonjour,\n\nVoici votre code de réinitialisation Meetsme : %s\nIl expire dans 15 minutes.\n\nSi vous n'êtes pas à l'origine de cette demande, ignorez ce message.", code)
	if err := s.mailer.Send(ctx, email, "Votre code Meetsme", body); err != nil {
		// Do not leak delivery failures to the caller (enumeration), but log them.
		log.Printf(`{"event":"password_reset_mail_failed","error":%q}`, err.Error())
	}
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, req ResetPasswordRequest) error {
	if err := ValidatePassword("newPassword", req.NewPassword); err != nil {
		return err
	}
	email := NormalizeEmail(req.Email)
	code := strings.TrimSpace(req.Code)
	if len(code) != 6 {
		return ErrInvalidResetCode
	}
	userID, _, err := s.repo.GetPasswordHashByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	stored, err := s.repo.GetLatestResetCode(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	if stored.Attempts >= maxResetAttempts || s.now().After(stored.ExpiresAt) {
		return ErrInvalidResetCode
	}
	if !hmac.Equal([]byte(stored.CodeHash), []byte(s.hashResetCode(userID, code))) {
		if err := s.repo.IncrementResetAttempts(ctx, stored.ID); err != nil {
			return err
		}
		return ErrInvalidResetCode
	}
	if err := s.repo.ConsumeResetCode(ctx, stored.ID); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcryptCost)
	if err != nil {
		return err
	}
	if err := s.repo.UpdatePassword(ctx, userID, string(hash)); err != nil {
		return err
	}
	return s.repo.RevokeAllSessions(ctx, userID, "")
}

func (s *Service) ChangePassword(ctx context.Context, userID, sessionID string, req ChangePasswordRequest) error {
	if err := s.checkPassword(ctx, userID, req.CurrentPassword); err != nil {
		return err
	}
	if err := ValidatePassword("newPassword", req.NewPassword); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcryptCost)
	if err != nil {
		return err
	}
	if err := s.repo.UpdatePassword(ctx, userID, string(hash)); err != nil {
		return err
	}
	return s.repo.RevokeAllSessions(ctx, userID, sessionID)
}

// DeleteAccount permanently removes the account and every associated datum,
// including the stored photo files.
func (s *Service) DeleteAccount(ctx context.Context, userID, password string) error {
	if err := s.checkPassword(ctx, userID, password); err != nil {
		return err
	}
	keys, err := s.repo.ListPhotoKeys(ctx, userID)
	if err != nil {
		return err
	}
	partners, err := s.repo.ListPartners(ctx, userID)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteUser(ctx, userID); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	for _, key := range keys {
		if err := s.store.Delete(key); err != nil {
			log.Printf(`{"event":"photo_file_delete_failed","key":%q,"error":%q}`, key, err.Error())
		}
	}
	for _, p := range partners {
		s.publisher.Publish(p.UserID, realtime.Event{
			Type: realtime.EventConversationRemoved,
			Data: map[string]string{"conversationId": p.ConversationID},
		})
	}
	return nil
}

func (s *Service) checkPassword(ctx context.Context, userID, password string) error {
	if password == "" || len(password) > 128 {
		return ErrInvalidCredentials
	}
	hash, err := s.repo.GetPasswordHashByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrUserNotFound
		}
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
	session, err := s.repo.CreateSession(ctx, userID, hashToken(refresh), userAgent, ip, s.now().Add(refreshTokenTTL))
	if err != nil {
		return Tokens{}, err
	}
	access, err := authtoken.Issue(s.jwtSecret, userID, session.ID, s.now())
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *Service) hashResetCode(userID, code string) string {
	mac := hmac.New(sha256.New, s.jwtSecret)
	mac.Write([]byte("password-reset:" + userID + ":" + code))
	return hex.EncodeToString(mac.Sum(nil))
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

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
