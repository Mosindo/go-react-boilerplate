// Package mailer sends transactional e-mails (account recovery).
package mailer

import (
	"context"
	"fmt"
	"log"
	"net/smtp"
	"strings"
	"time"
)

type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

type SMTP struct {
	addr string
	auth smtp.Auth
	from string
}

func NewSMTP(host string, port int, username, password, from string) *SMTP {
	var auth smtp.Auth
	if username != "" {
		auth = smtp.PlainAuth("", username, password, host)
	}
	return &SMTP{addr: fmt.Sprintf("%s:%d", host, port), auth: auth, from: from}
}

// Send uses STARTTLS automatically when the server advertises it.
func (m *SMTP) Send(_ context.Context, to, subject, body string) error {
	if strings.ContainsAny(to, "\r\n") || strings.ContainsAny(subject, "\r\n") {
		return fmt.Errorf("invalid header value")
	}
	msg := strings.Join([]string{
		"From: " + m.from,
		"To: " + to,
		"Subject: " + subject,
		"Date: " + time.Now().UTC().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")
	return smtp.SendMail(m.addr, m.auth, m.from, []string{to}, []byte(msg))
}

// Log prints e-mails to the server log. Only wired in development, where
// it lets developers read password-reset codes without an SMTP server.
type Log struct{}

func (Log) Send(_ context.Context, to, subject, body string) error {
	log.Printf(`{"event":"dev_mail","to":%q,"subject":%q,"body":%q}`, to, subject, body)
	return nil
}

// Disabled drops e-mails (production without SMTP configured).
type Disabled struct{}

func (Disabled) Send(context.Context, string, string, string) error {
	log.Printf(`{"event":"mail_disabled","detail":"SMTP_HOST not configured; e-mail not sent"}`)
	return nil
}
