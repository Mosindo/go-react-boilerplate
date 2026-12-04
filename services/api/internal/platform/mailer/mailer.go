// Package mailer sends transactional e-mails (account recovery).
package mailer

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"example.com/api/internal/platform/config"
)

var ErrDisabled = errors.New("mailer disabled: configure SMTP_HOST")

type Message struct {
	To      string
	Subject string
	Body    string
}

type Mailer interface {
	Send(ctx context.Context, msg Message) error
}

// New picks the mailer for the environment: SMTP when configured, otherwise a
// console mailer in development/test (so recovery codes are visible locally)
// and a disabled mailer in production (codes must never land in logs).
func New(cfg config.Config) Mailer {
	if cfg.SMTP.Enabled() {
		return &SMTPMailer{cfg: cfg.SMTP}
	}
	if cfg.IsProduction() {
		return disabledMailer{}
	}
	return ConsoleMailer{}
}

type disabledMailer struct{}

func (disabledMailer) Send(context.Context, Message) error { return ErrDisabled }

// ConsoleMailer prints e-mails to stdout. Development only.
type ConsoleMailer struct{}

func (ConsoleMailer) Send(_ context.Context, msg Message) error {
	log.Printf(`{"event":"dev_mail","to":%q,"subject":%q,"body":%q}`, msg.To, msg.Subject, msg.Body)
	return nil
}

type SMTPMailer struct {
	cfg config.SMTPConfig
}

func (m *SMTPMailer) Send(ctx context.Context, msg Message) error {
	if strings.ContainsAny(msg.To+msg.Subject, "\r\n") {
		return errors.New("header injection attempt")
	}
	addr := net.JoinHostPort(m.cfg.Host, strconv.Itoa(m.cfg.Port))
	var auth smtp.Auth
	if m.cfg.Username != "" {
		auth = smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
	}
	body := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n",
		m.cfg.From, msg.To, msg.Subject, time.Now().UTC().Format(time.RFC1123Z), msg.Body,
	)

	done := make(chan error, 1)
	go func() {
		done <- smtp.SendMail(addr, auth, m.cfg.From, []string{msg.To}, []byte(body))
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
