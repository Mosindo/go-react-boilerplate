package chat

import (
	"strings"
	"testing"
)

func TestNormalizeMessage(t *testing.T) {
	if got, err := NormalizeMessage("  salut  "); err != nil || got != "salut" {
		t.Fatalf("unexpected %q %v", got, err)
	}
	if _, err := NormalizeMessage("   \n "); err != ErrEmptyMessage {
		t.Fatalf("expected ErrEmptyMessage, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", 2001)); err != ErrMessageTooLong {
		t.Fatalf("expected ErrMessageTooLong, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", 2000)); err != nil {
		t.Fatalf("2000 runes must be accepted: %v", err)
	}
}
