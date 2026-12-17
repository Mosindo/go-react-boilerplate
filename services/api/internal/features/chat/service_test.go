package chat

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeMessage(t *testing.T) {
	got, err := NormalizeMessage("  salut\u0000 toi\n:)  ")
	if err != nil || got != "salut toi\n:)" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := NormalizeMessage(" \n\t "); !errors.Is(err, ErrEmptyMessage) {
		t.Fatalf("expected empty error, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", MaxMessageRunes+1)); !errors.Is(err, ErrMessageTooLong) {
		t.Fatalf("expected too long, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", MaxMessageRunes)); err != nil {
		t.Fatalf("2000 runes must be accepted: %v", err)
	}
}
