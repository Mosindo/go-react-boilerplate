package chat

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeContent(t *testing.T) {
	got, err := normalizeContent("  Salut\x07 !\nÇa va ?  ")
	if err != nil || got != "Salut !\nÇa va ?" {
		t.Fatalf("unexpected result %q, %v", got, err)
	}
	if _, err := normalizeContent(" \n\t "); !errors.Is(err, ErrEmptyMessage) {
		t.Fatalf("expected ErrEmptyMessage, got %v", err)
	}
	if _, err := normalizeContent(strings.Repeat("é", MaxMessageRunes+1)); !errors.Is(err, ErrMessageTooLong) {
		t.Fatalf("expected ErrMessageTooLong, got %v", err)
	}
	if _, err := normalizeContent(strings.Repeat("é", MaxMessageRunes)); err != nil {
		t.Fatalf("2000 runes must be accepted: %v", err)
	}
}
