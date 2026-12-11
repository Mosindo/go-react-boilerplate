package auth

import (
	"errors"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail("  Alice.Doe@Example.COM ")
	if err != nil || got != "alice.doe@example.com" {
		t.Fatalf("expected normalized email, got %q (%v)", got, err)
	}
	for _, bad := range []string{"", "not-an-email", "a@b", "Alice <alice@example.com>", "a@@example.com"} {
		if _, err := NormalizeEmail(bad); !errors.Is(err, ErrInvalidEmail) {
			t.Fatalf("expected %q to be rejected, got %v", bad, err)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("Password123"); err != nil {
		t.Fatalf("expected valid password: %v", err)
	}
	for _, bad := range []string{"short1", "onlyletters", "12345678", "a1" + string(make([]byte, 71))} {
		if err := ValidatePassword(bad); !errors.Is(err, ErrWeakPassword) {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}
}

func TestRandomDigits(t *testing.T) {
	code, err := randomDigits(6)
	if err != nil || len(code) != 6 {
		t.Fatalf("unexpected code %q (%v)", code, err)
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			t.Fatalf("non digit in code %q", code)
		}
	}
}
