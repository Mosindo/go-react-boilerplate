// Package mailer sends transactional e-mails (password reset codes).
package mailer

import (
	"context"
	"fmt"
	"log"
	"net/smtp"
	"strings"
)

type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

// SMTP sends mail through a standard SMTP relay using STARTTLS when offered.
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

func (s *SMTP) Send(_ context.Context, to, subject, body string) error {
	if strings.ContainsAny(to+subject, "\r\n") {
		return fmt.Errorf("invalid mail header")
	}
	msg := "From: " + s.from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n\r\n" +
		body
	return smtp.SendMail(s.addr, s.auth, s.from, []string{to}, []byte(msg))
}

// Log prints e-mails to the server log. It is only wired outside production
// so that password recovery can be exercised locally without an SMTP relay.
type Log struct{}

func (Log) Send(_ context.Context, to, subject, body string) error {
	log.Printf(`{"event":"dev_mail","to":%q,"subject":%q,"body":%q}`, to, subject, body)
	return nil
}

// Disabled refuses to send; used in production when SMTP is not configured.
type Disabled struct{}

func (Disabled) Send(context.Context, string, string, string) error {
	return fmt.Errorf("mailer not configured")
}
