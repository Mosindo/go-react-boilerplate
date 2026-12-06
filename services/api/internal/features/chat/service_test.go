package chat

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeBody(t *testing.T) {
	got, err := NormalizeBody("  Salut\u0000 !\n  ")
	if err != nil || got != "Salut !" {
		t.Fatalf("unexpected result %q, %v", got, err)
	}
	if _, err := NormalizeBody(" \n\t "); !errors.Is(err, ErrEmptyMessage) {
		t.Fatalf("expected empty message error, got %v", err)
	}
	if _, err := NormalizeBody(strings.Repeat("é", MaxMessageRunes+1)); !errors.Is(err, ErrMessageTooLong) {
		t.Fatalf("expected too long error, got %v", err)
	}
	if _, err := NormalizeBody(strings.Repeat("é", MaxMessageRunes)); err != nil {
		t.Fatalf("limit is inclusive: %v", err)
	}
}
