// Package mailer sends transactional e-mails (account recovery).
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
)

type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

// LogMailer is used when SMTP is not configured. In development it prints the
// message (so recovery codes can be used locally); otherwise it only records
// that an e-mail could not be delivered, without leaking its content.
type LogMailer struct {
	RevealContent bool
}

func (m LogMailer) Send(_ context.Context, to, subject, body string) error {
	if m.RevealContent {
		log.Printf(`{"event":"mail_dev_outbox","to":%q,"subject":%q,"body":%q}`, to, subject, body)
		return nil
	}
	log.Printf(`{"event":"mail_not_sent","reason":"smtp not configured","subject":%q}`, subject)
	return nil
}

type SMTPMailer struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func (m SMTPMailer) Send(_ context.Context, to, subject, body string) error {
	if strings.ContainsAny(to, "\r\n") || strings.ContainsAny(subject, "\r\n") {
		return fmt.Errorf("invalid header value")
	}
	addr := net.JoinHostPort(m.Host, strconv.Itoa(m.Port))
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
	return smtp.SendMail(addr, auth, m.From, []string{to}, []byte(msg))
}
