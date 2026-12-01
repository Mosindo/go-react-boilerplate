package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	"example.com/api/internal/platform/mailer"
	"golang.org/x/crypto/bcrypt"
)

const (
	resetCodeTTL      = 30 * time.Minute
	resetCodeLength   = 10
	resetCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no 0/O/1/I ambiguity
)

var ErrInvalidResetCode = errors.New("invalid or expired reset code")

// RequestPasswordReset e-mails a one-time code. It never reveals whether the
// address has an account (the handler always answers 202).
func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	stored, err := s.repo.GetUserAuthByEmail(ctx, normalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return nil
		}
		return err
	}

	code, err := generateResetCode()
	if err != nil {
		return err
	}
	if err := s.repo.CreatePasswordResetToken(ctx, stored.User.ID, hashRefreshToken(code), time.Now().Add(resetCodeTTL)); err != nil {
		return err
	}
	if s.mailer == nil {
		return errors.New("mailer not configured")
	}
	return s.mailer.Send(ctx, mailer.Message{
		To:      stored.User.Email,
		Subject: "Votre code de récupération Accord",
		Body: fmt.Sprintf(
			"Bonjour,\n\nVoici votre code pour choisir un nouveau mot de passe : %s\n\nIl expire dans 30 minutes. Si vous n'êtes pas à l'origine de cette demande, ignorez ce message.\n",
			code,
		),
	})
}

// ResetPassword consumes a code, sets the new password and revokes every
// existing session of the account.
func (s *Service) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	normalizedCode := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
	if len(normalizedCode) != resetCodeLength {
		return ErrInvalidResetCode
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	err = s.repo.ConsumePasswordResetToken(ctx, normalizeEmail(email), hashRefreshToken(normalizedCode), string(hash), time.Now())
	if errors.Is(err, ErrRepositoryNotFound) {
		return ErrInvalidResetCode
	}
	return err
}

func generateResetCode() (string, error) {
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
