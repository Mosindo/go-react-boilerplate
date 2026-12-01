package chat

import (
	"strings"
	"testing"
)

func TestNormalizeMessage(t *testing.T) {
	got, err := NormalizeMessage("  salut\x00 !\n ça va ?  ")
	if err != nil || got != "salut !\n ça va ?" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := NormalizeMessage(" \n\t "); err != ErrEmptyMessage {
		t.Fatalf("expected ErrEmptyMessage, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", MaxMessageRunes)); err != nil {
		t.Fatalf("limit is in runes, not bytes: %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("a", MaxMessageRunes+1)); err != ErrMessageTooLong {
		t.Fatalf("expected ErrMessageTooLong, got %v", err)
	}
}
