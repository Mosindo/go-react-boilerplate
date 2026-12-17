// Package mailer sends transactional emails (password reset codes).
package mailer

import (
	"context"
	"fmt"
	"log"
	"net/smtp"
	"strconv"
	"strings"

	"example.com/api/internal/platform/config"
)

type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

// New returns an SMTP mailer when SMTP is configured. Otherwise, in
// development/test it logs messages to stdout so flows can be exercised
// locally; in production it refuses to send and logs a warning without the
// message content (which may contain secrets).
func New(cfg config.Config) Mailer {
	if cfg.SMTP.Enabled() {
		return &SMTPMailer{cfg: cfg.SMTP}
	}
	return &LogMailer{revealContent: !cfg.IsProduction()}
}

type SMTPMailer struct {
	cfg config.SMTPConfig
}

func (m *SMTPMailer) Send(_ context.Context, to, subject, body string) error {
	if strings.ContainsAny(to, "\r\n") || strings.ContainsAny(subject, "\r\n") {
		return fmt.Errorf("invalid header value")
	}
	addr := m.cfg.Host + ":" + strconv.Itoa(m.cfg.Port)
	var auth smtp.Auth
	if m.cfg.Username != "" {
		auth = smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
	}
	msg := "From: " + m.cfg.From + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n\r\n" +
		body + "\r\n"
	return smtp.SendMail(addr, auth, m.cfg.From, []string{to}, []byte(msg))
}

type LogMailer struct {
	revealContent bool
}

func (m *LogMailer) Send(_ context.Context, to, subject, body string) error {
	if !m.revealContent {
		log.Printf(`{"event":"mail_not_sent","reason":"SMTP not configured","subject":%q}`, subject)
		return nil
	}
	log.Printf("[dev-mailer] to=%s subject=%q\n%s", to, subject, body)
	return nil
}
