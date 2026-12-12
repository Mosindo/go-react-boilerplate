// Package mailer sends transactional emails (password reset codes).
package mailer

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/smtp"
	"strings"
)

// Mailer sends a plain-text email.
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
	// Configured reports whether emails actually leave the server.
	Configured() bool
}

// SMTPConfig configures the SMTP mailer.
type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

// New returns an SMTP mailer when host and sender are configured, otherwise a
// no-op mailer that only logs that an email would have been sent (never its content).
func New(cfg SMTPConfig) Mailer {
	if cfg.Host == "" || cfg.From == "" {
		return noopMailer{}
	}
	if cfg.Port == "" {
		cfg.Port = "587"
	}
	return smtpMailer{cfg: cfg}
}

type smtpMailer struct {
	cfg SMTPConfig
}

func (m smtpMailer) Configured() bool { return true }

func (m smtpMailer) Send(_ context.Context, to, subject, body string) error {
	if strings.ContainsAny(to+subject, "\r\n") {
		return fmt.Errorf("invalid header value")
	}
	msg := strings.Join([]string{
		"From: " + m.cfg.From,
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")
	var auth smtp.Auth
	if m.cfg.Username != "" {
		auth = smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
	}
	return smtp.SendMail(net.JoinHostPort(m.cfg.Host, m.cfg.Port), auth, m.cfg.From, []string{to}, []byte(msg))
}

type noopMailer struct{}

func (noopMailer) Configured() bool { return false }

func (noopMailer) Send(_ context.Context, _, subject, _ string) error {
	log.Printf(`{"event":"mail_skipped","reason":"SMTP not configured","subject":%q}`, subject)
	return nil
}
