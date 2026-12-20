package chat

import (
	"strings"
	"testing"
)

func TestNormalizeBody(t *testing.T) {
	got, err := NormalizeBody("  hello\x00 world \n ")
	if err != nil || got != "hello world" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := NormalizeBody(" \n\t "); err == nil {
		t.Fatal("blank message must be rejected")
	}
	if _, err := NormalizeBody(strings.Repeat("é", MaxMessageRunes)); err != nil {
		t.Fatalf("2000 runes must be accepted: %v", err)
	}
	if _, err := NormalizeBody(strings.Repeat("é", MaxMessageRunes+1)); err == nil {
		t.Fatal("2001 runes must be rejected")
	}
}
