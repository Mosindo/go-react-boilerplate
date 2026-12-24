package mailer

import (
	"bufio"
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

func listen(t *testing.T) (net.Listener, SMTP) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l, SMTP{Host: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port, From: "Meetsme <no-reply@example.com>"}
}

func TestSMTPSend(t *testing.T) {
	l, m := listen(t)
	received := make(chan string, 1)
	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		reply := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
		var log strings.Builder
		reply("220 test")
		scanner := bufio.NewScanner(conn)
		inData := false
		for scanner.Scan() {
			line := scanner.Text()
			log.WriteString(line + "\n")
			switch {
			case inData:
				if line == "." {
					inData = false
					reply("250 queued")
				}
			case line == "DATA":
				inData = true
				reply("354 go")
			case line == "QUIT":
				reply("221 bye")
				received <- log.String()
				return
			default:
				reply("250 ok")
			}
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := m.Send(ctx, "ana@example.com", "Votre code de récupération", "Bonjour,\nCode : 12345678"); err != nil {
		t.Fatal(err)
	}
	got := <-received
	for _, want := range []string{
		"MAIL FROM:<no-reply@example.com>",
		"RCPT TO:<ana@example.com>",
		`From: "Meetsme" <no-reply@example.com>`,
		"Subject: =?utf-8?q?Votre_code_de_r=C3=A9cup=C3=A9ration?=",
		"Code : 12345678",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestSMTPSendGivesUpOnSilentServer(t *testing.T) {
	l, m := listen(t)
	go func() {
		if conn, err := l.Accept(); err == nil {
			defer conn.Close()
			time.Sleep(5 * time.Second)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	if err := m.Send(ctx, "ana@example.com", "s", "b"); err == nil {
		t.Fatal("expected a timeout")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("gave up after %s", elapsed)
	}
}

func TestSMTPRejectsHeaderInjection(t *testing.T) {
	if err := (SMTP{From: "a@example.com"}).Send(context.Background(), "x@example.com\r\nBcc: y@example.com", "s", "b"); err == nil {
		t.Fatal("expected an error")
	}
}
