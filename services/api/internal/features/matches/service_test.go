package matches

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeBody(t *testing.T) {
	if got, err := NormalizeBody("  salut !  "); err != nil || got != "salut !" {
		t.Fatalf("got %q %v", got, err)
	}
	if _, err := NormalizeBody("   \n "); !errors.Is(err, ErrEmptyMessage) {
		t.Fatalf("expected ErrEmptyMessage, got %v", err)
	}
	if _, err := NormalizeBody(strings.Repeat("é", MaxMessageRunes+1)); !errors.Is(err, ErrTooLong) {
		t.Fatalf("expected ErrTooLong, got %v", err)
	}
	if _, err := NormalizeBody(strings.Repeat("é", MaxMessageRunes)); err != nil {
		t.Fatalf("max length must be accepted: %v", err)
	}
}
