package chat

import (
	"strings"
	"testing"
)

func TestNormalizeMessage(t *testing.T) {
	got, err := NormalizeMessage("  Salut\x07 !\nÇa va ?  ")
	if err != nil || got != "Salut !\nÇa va ?" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := NormalizeMessage(" \n\t "); err != ErrEmptyMessage {
		t.Fatalf("expected ErrEmptyMessage, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", MaxMessageRunes+1)); err != ErrMessageTooLong {
		t.Fatalf("expected ErrMessageTooLong, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", MaxMessageRunes)); err != nil {
		t.Fatalf("2000 runes should be accepted: %v", err)
	}
}
