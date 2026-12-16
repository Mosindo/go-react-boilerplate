// Package mailer sends transactional emails (account recovery codes).
package mailer

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"example.com/api/internal/platform/config"
)

// Mailer delivers a plain-text email.
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

// New picks SMTP when configured. Without SMTP, development/test environments
// log emails to stdout so recovery can be exercised locally; production drops
// them (and warns at startup) so secrets never end up in logs.
func New(cfg config.Config) Mailer {
	if cfg.SMTP.Enabled() {
		return &SMTPMailer{cfg: cfg.SMTP}
	}
	if cfg.IsProduction() {
		log.Printf(`{"event":"mailer_disabled","detail":"SMTP_HOST not set: account recovery emails will not be delivered"}`)
		return DiscardMailer{}
	}
	return LogMailer{}
}

type SMTPMailer struct {
	cfg config.SMTPConfig
}

func (m *SMTPMailer) Send(ctx context.Context, to, subject, body string) error {
	if strings.ContainsAny(to, "\r\n") || strings.ContainsAny(subject, "\r\n") {
		return fmt.Errorf("invalid email header value")
	}
	addr := net.JoinHostPort(m.cfg.Host, strconv.Itoa(m.cfg.Port))
	msg := strings.Join([]string{
		"From: " + m.cfg.From,
		"To: " + to,
		"Subject: " + subject,
		"Date: " + time.Now().UTC().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	var auth smtp.Auth
	if m.cfg.Username != "" {
		auth = smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
	}

	done := make(chan error, 1)
	go func() {
		done <- smtp.SendMail(addr, auth, m.cfg.From, []string{to}, []byte(msg))
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// LogMailer prints emails (development only).
type LogMailer struct{}

func (LogMailer) Send(_ context.Context, to, subject, body string) error {
	log.Printf("[dev-mailer] to=%s subject=%q\n%s", to, subject, body)
	return nil
}

// DiscardMailer drops emails.
type DiscardMailer struct{}

func (DiscardMailer) Send(context.Context, string, string, string) error { return nil }
