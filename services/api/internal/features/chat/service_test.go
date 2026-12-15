package chat

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeBody(t *testing.T) {
	got, err := NormalizeBody("  hello\x00 there\n  ")
	if err != nil || got != "hello there" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := NormalizeBody(" \n\t "); !errors.Is(err, ErrEmptyMessage) {
		t.Fatalf("expected empty error, got %v", err)
	}
	if _, err := NormalizeBody(strings.Repeat("é", MaxMessageRunes+1)); !errors.Is(err, ErrMessageTooLong) {
		t.Fatalf("expected too long, got %v", err)
	}
	if _, err := NormalizeBody(strings.Repeat("é", MaxMessageRunes)); err != nil {
		t.Fatalf("max length must be accepted: %v", err)
	}
}

func TestPreviewTruncates(t *testing.T) {
	p := preview(strings.Repeat("a ", 100))
	if !strings.HasSuffix(p, "…") || len([]rune(p)) != 81 {
		t.Fatalf("unexpected preview %q", p)
	}
}
