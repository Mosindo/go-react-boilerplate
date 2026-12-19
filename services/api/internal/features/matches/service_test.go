package matches

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeMessage(t *testing.T) {
	got, err := NormalizeMessage("  Salut\x00 !\n  ")
	if err != nil || got != "Salut !" {
		t.Fatalf("got %q %v", got, err)
	}
	if _, err := NormalizeMessage(" \n\t "); !errors.Is(err, ErrEmptyMessage) {
		t.Fatalf("expected ErrEmptyMessage, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", MaxMessageRunes+1)); !errors.Is(err, ErrMessageTooLong) {
		t.Fatalf("expected ErrMessageTooLong, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", MaxMessageRunes)); err != nil {
		t.Fatalf("max length should be accepted: %v", err)
	}
}
