package chat

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeMessage(t *testing.T) {
	got, err := NormalizeMessage("  salut\x07 !\n  ")
	if err != nil || got != "salut !" {
		t.Fatalf("unexpected %q (%v)", got, err)
	}
	if _, err := NormalizeMessage(" \n\t "); !errors.Is(err, ErrEmptyMessage) {
		t.Fatalf("expected empty message error, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", 2001)); !errors.Is(err, ErrMessageTooLong) {
		t.Fatalf("expected too long error, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", 2000)); err != nil {
		t.Fatalf("2000 runes must be accepted: %v", err)
	}
}
