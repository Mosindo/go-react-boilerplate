// Package mailer sends transactional e-mails (account recovery).
package mailer

import (
	"context"
	"fmt"
	"log"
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

// New picks the SMTP mailer when configured. Without SMTP, development and
// test environments log e-mails to stdout so recovery can be exercised
// locally; production silently drops them (and warns at startup).
func New(cfg config.Config) Mailer {
	if cfg.SMTP.Enabled() {
		return &SMTPMailer{cfg: cfg.SMTP}
	}
	if cfg.IsProduction() {
		log.Printf(`{"event":"mailer_disabled","detail":"SMTP_HOST is not set; account recovery e-mails will not be delivered"}`)
		return DisabledMailer{}
	}
	return LogMailer{}
}

type SMTPMailer struct {
	cfg config.SMTPConfig
}

func (m *SMTPMailer) Send(_ context.Context, msg Message) error {
	if strings.ContainsAny(msg.To, "\r\n") || strings.ContainsAny(msg.Subject, "\r\n") {
		return fmt.Errorf("invalid e-mail header")
	}
	addr := m.cfg.Host + ":" + strconv.Itoa(m.cfg.Port)
	var auth smtp.Auth
	if m.cfg.Username != "" {
		auth = smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
	}
	headers := []string{
		"From: " + m.cfg.From,
		"To: " + msg.To,
		"Subject: " + msg.Subject,
		"Date: " + time.Now().UTC().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
	}
	body := strings.Join(headers, "\r\n") + "\r\n\r\n" + strings.ReplaceAll(msg.Body, "\n", "\r\n")
	// net/smtp upgrades to STARTTLS automatically when the server offers it.
	return smtp.SendMail(addr, auth, m.cfg.From, []string{msg.To}, []byte(body))
}

type LogMailer struct{}

func (LogMailer) Send(_ context.Context, msg Message) error {
	log.Printf("[dev-mailer] to=%s subject=%q\n%s", msg.To, msg.Subject, msg.Body)
	return nil
}

type DisabledMailer struct{}

func (DisabledMailer) Send(context.Context, Message) error { return nil }
