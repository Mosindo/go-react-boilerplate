package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	valid := []string{"Password1", "motdepasse9", "élan2024x"}
	invalid := []string{"short1", "onlyletters", "12345678", strings.Repeat("a1", 40)}
	for _, p := range valid {
		if err := ValidatePassword(p); err != nil {
			t.Errorf("expected %q to be valid, got %v", p, err)
		}
	}
	for _, p := range invalid {
		if err := ValidatePassword(p); !errors.Is(err, ErrWeakPassword) {
			t.Errorf("expected %q to be rejected", p)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Alice@Example.COM "); got != "alice@example.com" {
		t.Fatalf("unexpected normalized email %q", got)
	}
}

func TestRandomCodeAlphabet(t *testing.T) {
	code, err := randomCode()
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != resetCodeLength {
		t.Fatalf("unexpected code length %d", len(code))
	}
	for _, r := range code {
		if !strings.ContainsRune(resetCodeAlphabet, r) {
			t.Fatalf("unexpected rune %q in code", r)
		}
	}
}

func TestValidEmail(t *testing.T) {
	for _, ok := range []string{"a@b.co", "lea.martin+test@exemple.fr"} {
		if !ValidEmail(ok) {
			t.Errorf("expected %q to be valid", ok)
		}
	}
	for _, bad := range []string{"", "nope", "a@b", "Name <a@b.co>", "a@b.co\r\nBcc: x@y.z", "a b@c.de"} {
		if ValidEmail(bad) {
			t.Errorf("expected %q to be invalid", bad)
		}
	}
}
