// Package mailer sends transactional emails (account recovery codes).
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

// SMTP delivers mail through an SMTP relay. net/smtp upgrades to STARTTLS
// automatically when the server supports it.
type SMTP struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func (m SMTP) Send(_ context.Context, to, subject, body string) error {
	if strings.ContainsAny(to, "\r\n") || strings.ContainsAny(subject, "\r\n") {
		return fmt.Errorf("invalid mail header value")
	}
	var auth smtp.Auth
	if m.Username != "" {
		auth = smtp.PlainAuth("", m.Username, m.Password, m.Host)
	}
	msg := strings.Join([]string{
		"From: " + m.From,
		"To: " + to,
		"Subject: " + subject,
		"Date: " + time.Now().UTC().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")
	return smtp.SendMail(fmt.Sprintf("%s:%d", m.Host, m.Port), auth, m.From, []string{to}, []byte(msg))
}

// Log is a development mailer: it prints the email to the server log
// instead of sending it. It must never be used in production.
type Log struct{}

func (Log) Send(_ context.Context, to, subject, body string) error {
	log.Printf(`{"event":"dev_mail","to":%q,"subject":%q,"body":%q}`, to, subject, body)
	return nil
}

// Disabled drops emails. Used in production when SMTP is not configured so
// that secrets never end up in logs.
type Disabled struct{}

func (Disabled) Send(_ context.Context, to, _, _ string) error {
	log.Printf(`{"event":"mail_not_sent","reason":"smtp not configured"}`)
	return nil
}
