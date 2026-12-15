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

type Message struct {
	To      string
	Subject string
	Body    string
}

type Mailer interface {
	Send(ctx context.Context, msg Message) error
}

// New returns an SMTP mailer when SMTP is configured. Otherwise it returns a
// development mailer that prints messages to the server log, which is only
// allowed outside production.
func New(cfg config.Config) Mailer {
	if cfg.SMTP.Enabled() {
		return &SMTP{cfg: cfg.SMTP}
	}
	if cfg.IsProduction() {
		log.Printf(`{"event":"mailer_disabled","detail":"SMTP_HOST is not set; account recovery emails will not be delivered"}`)
		return disabled{}
	}
	return LogMailer{}
}

// LogMailer writes emails to stdout. Development only.
type LogMailer struct{}

func (LogMailer) Send(_ context.Context, msg Message) error {
	log.Printf(`{"event":"dev_mail","to":%q,"subject":%q,"body":%q}`, msg.To, msg.Subject, msg.Body)
	return nil
}

type disabled struct{}

func (disabled) Send(context.Context, Message) error {
	return fmt.Errorf("mail delivery is not configured")
}

// SMTP delivers mail through an SMTP relay using STARTTLS when available.
type SMTP struct {
	cfg config.SMTPConfig
}

func (s *SMTP) Send(ctx context.Context, msg Message) error {
	if strings.ContainsAny(msg.To, "\r\n") || strings.ContainsAny(msg.Subject, "\r\n") {
		return fmt.Errorf("invalid header value")
	}
	addr := net.JoinHostPort(s.cfg.Host, strconv.Itoa(s.cfg.Port))
	var auth smtp.Auth
	if s.cfg.Username != "" {
		auth = smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)
	}
	body := strings.Join([]string{
		"From: " + s.cfg.From,
		"To: " + msg.To,
		"Subject: " + msg.Subject,
		"Date: " + time.Now().UTC().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		msg.Body,
	}, "\r\n")

	done := make(chan error, 1)
	go func() {
		done <- smtp.SendMail(addr, auth, s.cfg.From, []string{msg.To}, []byte(body))
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
