package chat

import (
	"strings"
	"testing"

	"example.com/api/internal/platform/apperr"
)

func TestValidateMessage(t *testing.T) {
	got, err := ValidateMessage("  Salut\r\ntoi \x07 ")
	if err != nil || got != "Salut\ntoi" {
		t.Fatalf("got %q %v", got, err)
	}
	if _, err := ValidateMessage(" \n\t "); !apperr.Is(err, "empty_message") {
		t.Fatalf("expected empty_message, got %v", err)
	}
	if _, err := ValidateMessage(strings.Repeat("é", 2001)); !apperr.Is(err, "message_too_long") {
		t.Fatalf("expected message_too_long, got %v", err)
	}
	if _, err := ValidateMessage(strings.Repeat("é", 2000)); err != nil {
		t.Fatalf("2000 runes must be accepted: %v", err)
	}
}
