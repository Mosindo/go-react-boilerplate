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
	"strings"
	"time"
	"unicode"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/mailer"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailExists         = apperr.Conflict("email_taken", "Un compte existe déjà avec cet e-mail.")
	ErrInvalidCredentials  = apperr.Unauthorized("invalid_credentials", "E-mail ou mot de passe incorrect.")
	ErrInvalidRefreshToken = apperr.Unauthorized("invalid_refresh_token", "Session expirée. Reconnectez-vous.")
	ErrUserNotFound        = apperr.Unauthorized("user_not_found", "Compte introuvable.")
	ErrWeakPassword        = apperr.BadRequest("weak_password", "Le mot de passe doit contenir 8 à 72 caractères, dont au moins une lettre et un chiffre.")
	ErrInvalidEmail        = apperr.BadRequest("invalid_email", "Adresse e-mail invalide.")
	ErrInvalidResetCode    = apperr.BadRequest("invalid_reset_code", "Code invalide ou expiré.")
	ErrWrongPassword       = apperr.Forbidden("wrong_password", "Mot de passe incorrect.")
)

const (
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 30 * 24 * time.Hour
	resetCodeTTL    = 30 * time.Minute
	resetAlphabet   = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	resetCodeLength = 8
)

// dummyHash keeps login timing similar whether or not the e-mail exists.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("timing-equalizer-password-1"), bcrypt.DefaultCost)

// FileRemover deletes stored media after an account is erased.
type FileRemover interface {
	Delete(ctx context.Context, key string) error
}

// Disconnector closes live connections of a user (realtime hub).
type Disconnector interface {
	Disconnect(userID string)
}

type Service struct {
	repo      Repository
	jwtSecret []byte
	mailer    mailer.Mailer
	files     FileRemover
	realtime  Disconnector
	now       func() time.Time
}

func NewService(repo Repository, jwtSecret []byte, m mailer.Mailer, files FileRemover, rt Disconnector) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret, mailer: m, files: files, realtime: rt, now: time.Now}
}

func (s *Service) Register(ctx context.Context, email, password, userAgent, ip string) (Tokens, User, error) {
	normalized := NormalizeEmail(email)
	if !looksLikeEmail(normalized) {
		return Tokens{}, User{}, ErrInvalidEmail
	}
	if err := ValidatePassword(password); err != nil {
		return Tokens{}, User{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return Tokens{}, User{}, err
	}
	stored, err := s.repo.CreateUser(ctx, normalized, string(hash))
	if err != nil {
		if errors.Is(err, ErrRepoEmailTaken) {
			return Tokens{}, User{}, ErrEmailExists
		}
		return Tokens{}, User{}, err
	}
	user := toUser(stored)
	tokens, err := s.issueSessionTokens(ctx, user.ID, userAgent, ip)
	return tokens, user, err
}

func (s *Service) Login(ctx context.Context, email, password, userAgent, ip string) (Tokens, User, error) {
	stored, err := s.repo.GetUserByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
			return Tokens{}, User{}, ErrInvalidCredentials
		}
		return Tokens{}, User{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)) != nil {
		return Tokens{}, User{}, ErrInvalidCredentials
	}
	_ = s.repo.TouchLastActive(ctx, stored.ID)
	tokens, err := s.issueSessionTokens(ctx, stored.ID, userAgent, ip)
	return tokens, toUser(stored), err
}

func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent, ip string) (Tokens, User, error) {
	currentHash := hashToken(strings.TrimSpace(refreshToken))
	if currentHash == "" {
		return Tokens{}, User{}, ErrInvalidRefreshToken
	}
	session, err := s.repo.GetActiveSessionByTokenHash(ctx, currentHash)
	if err != nil {
		if errors.Is(err, ErrRepoSessionGone) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}
	stored, err := s.repo.GetUserByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return Tokens{}, User{}, ErrUserNotFound
		}
		return Tokens{}, User{}, err
	}
	next, err := randomToken()
	if err != nil {
		return Tokens{}, User{}, err
	}
	rotated, err := s.repo.RotateSessionToken(ctx, session.ID, currentHash, hashToken(next), userAgent, ip, s.now().Add(refreshTokenTTL))
	if err != nil {
		if errors.Is(err, ErrRepoSessionGone) {
			return Tokens{}, User{}, ErrInvalidRefreshToken
		}
		return Tokens{}, User{}, err
	}
	_ = s.repo.TouchLastActive(ctx, stored.ID)
	access, err := s.signAccessToken(stored.ID, rotated.ID)
	if err != nil {
		return Tokens{}, User{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: next}, toUser(stored), nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	hash := hashToken(strings.TrimSpace(refreshToken))
	if hash == "" {
		return nil
	}
	return s.repo.RevokeSessionByTokenHash(ctx, hash)
}

func (s *Service) Me(ctx context.Context, userID string) (User, error) {
	stored, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}
	_ = s.repo.TouchLastActive(ctx, userID)
	return toUser(stored), nil
}

// ForgotPassword e-mails a one-time code. It never reveals whether the account exists.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	normalized := NormalizeEmail(email)
	stored, err := s.repo.GetUserByEmail(ctx, normalized)
	if err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return nil
		}
		return err
	}
	code, err := generateResetCode()
	if err != nil {
		return err
	}
	if err := s.repo.ReplaceResetToken(ctx, stored.ID, hashResetCode(stored.ID, code), s.now().Add(resetCodeTTL)); err != nil {
		return err
	}
	body := fmt.Sprintf("Bonjour,\n\nVoici votre code de réinitialisation Lueur : %s\n\nIl expire dans 30 minutes. Si vous n'êtes pas à l'origine de cette demande, ignorez cet e-mail.\n", code)
	if err := s.mailer.Send(ctx, stored.Email, "Votre code de réinitialisation Lueur", body); err != nil {
		log.Printf(`{"event":"mail_error","operation":"password_reset","error":%q}`, err.Error())
	}
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	stored, err := s.repo.GetUserByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	token, err := s.repo.GetActiveResetToken(ctx, stored.ID)
	if err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	claimed, err := s.repo.ClaimResetAttempt(ctx, token.ID)
	if err != nil {
		return err
	}
	if !claimed {
		return ErrInvalidResetCode
	}
	candidate := hashResetCode(stored.ID, NormalizeResetCode(code))
	if subtle.ConstantTimeCompare([]byte(candidate), []byte(token.TokenHash)) != 1 {
		return ErrInvalidResetCode
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.ConsumeResetToken(ctx, token.ID, stored.ID, string(hash)); err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return ErrInvalidResetCode
		}
		return err
	}
	s.realtime.Disconnect(stored.ID) // live sockets of revoked sessions must not keep receiving events
	return nil
}

func (s *Service) ChangePassword(ctx context.Context, userID, sessionID, current, next string) error {
	stored, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(current)) != nil {
		return ErrWrongPassword
	}
	if err := ValidatePassword(next); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.UpdatePassword(ctx, userID, string(hash), sessionID); err != nil {
		return err
	}
	// Other devices' sockets are closed; the current device reconnects with a new ticket.
	s.realtime.Disconnect(userID)
	return nil
}

// DeleteAccount permanently erases the account after re-checking the password.
func (s *Service) DeleteAccount(ctx context.Context, userID, password string) error {
	stored, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)) != nil {
		return ErrWrongPassword
	}
	keys, err := s.repo.DeleteUser(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	for _, key := range keys {
		if err := s.files.Delete(ctx, key); err != nil {
			log.Printf(`{"event":"file_delete_error","key":%q,"error":%q}`, key, err.Error())
		}
	}
	s.realtime.Disconnect(userID)
	return nil
}

func (s *Service) issueSessionTokens(ctx context.Context, userID, userAgent, ip string) (Tokens, error) {
	refresh, err := randomToken()
	if err != nil {
		return Tokens{}, err
	}
	session, err := s.repo.CreateSession(ctx, userID, hashToken(refresh), userAgent, ip, s.now().Add(refreshTokenTTL))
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
	now := s.now()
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

// ValidatePassword enforces 8..72 bytes (bcrypt's limit) with at least a letter and a digit.
func ValidatePassword(password string) error {
	if len([]rune(password)) < 8 || len(password) > 72 {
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

func looksLikeEmail(email string) bool {
	at := strings.LastIndex(email, "@")
	return len(email) >= 3 && len(email) <= 254 && at > 0 && at < len(email)-1 &&
		strings.Contains(email[at:], ".") && !strings.ContainsAny(email, " \t\r\n")
}

// NormalizeResetCode accepts codes typed with spaces, dashes or lowercase letters.
func NormalizeResetCode(code string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(code) {
		if strings.ContainsRune(resetAlphabet, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func generateResetCode() (string, error) {
	buf := make([]byte, resetCodeLength)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, resetCodeLength)
	for i, b := range buf {
		out[i] = resetAlphabet[int(b)%len(resetAlphabet)] // 256 is a multiple of 32: no modulo bias
	}
	return string(out), nil
}

func hashResetCode(userID, code string) string {
	sum := sha256.Sum256([]byte(userID + ":" + code))
	return hex.EncodeToString(sum[:])
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashToken(token string) string {
	if token == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func toUser(s StoredUser) User {
	return User{ID: s.ID, Email: s.Email, CreatedAt: s.CreatedAt, OnboardingComplete: s.OnboardingComplete}
}
