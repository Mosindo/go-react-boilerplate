package chat

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeMessage(t *testing.T) {
	got, err := NormalizeMessage("  hi\x07 there\n  ")
	if err != nil || got != "hi there" {
		t.Fatalf("got %q %v", got, err)
	}
	if _, err := NormalizeMessage("   "); !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("expected empty message to be rejected, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", MaxMessageLen+1)); !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("expected long message to be rejected, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", MaxMessageLen)); err != nil {
		t.Fatalf("2000 runes should be accepted: %v", err)
	}
}
