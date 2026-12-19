package auth

import (
	"errors"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail("  Alice.Doe@Example.COM ")
	if err != nil || got != "alice.doe@example.com" {
		t.Fatalf("got %q, %v", got, err)
	}
	for _, bad := range []string{"", "nope", "a@b", "Alice <a@b.com>", "a@@b.com", "a b@c.com"} {
		if _, err := NormalizeEmail(bad); !errors.Is(err, ErrInvalidEmail) {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	valid := []string{"Password1", "abcdefg1", "motdepasse2026"}
	invalid := []string{"short1", "onlyletters", "12345678", string(make([]byte, 73))}
	for _, p := range valid {
		if err := ValidatePassword(p); err != nil {
			t.Errorf("expected %q to be valid", p)
		}
	}
	for _, p := range invalid {
		if err := ValidatePassword(p); err == nil {
			t.Errorf("expected %q to be invalid", p)
		}
	}
}

func TestRandomCodeAlphabet(t *testing.T) {
	code, err := randomCode()
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != resetCodeLength {
		t.Fatalf("unexpected length %d", len(code))
	}
	for _, r := range code {
		found := false
		for _, a := range resetCodeAlphabet {
			if r == a {
				found = true
			}
		}
		if !found {
			t.Fatalf("unexpected rune %q", r)
		}
	}
}
