package chat

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeMessage(t *testing.T) {
	got, err := NormalizeMessage("  Salut\x00 !\n\tça va ?  ")
	if err != nil || got != "Salut !\n\tça va ?" {
		t.Fatalf("unexpected normalization %q (%v)", got, err)
	}
	if _, err := NormalizeMessage(" \n\x07 "); !errors.Is(err, ErrEmptyMessage) {
		t.Fatalf("expected empty message error, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", MaxMessageRunes+1)); !errors.Is(err, ErrMessageTooLong) {
		t.Fatalf("expected too long error, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", MaxMessageRunes)); err != nil {
		t.Fatalf("max length should be accepted: %v", err)
	}
}
