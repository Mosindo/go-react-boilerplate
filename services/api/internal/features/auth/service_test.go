package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	for _, ok := range []string{"Password1", "abcdefg1", "motdepassé9"} {
		if err := ValidatePassword(ok); err != nil {
			t.Errorf("%q should be accepted: %v", ok, err)
		}
	}
	for _, bad := range []string{"short1", "onlyletters", "12345678", ""} {
		if err := ValidatePassword(bad); !errors.Is(err, ErrWeakPassword) {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestResetCodeFormat(t *testing.T) {
	for i := 0; i < 50; i++ {
		code, err := generateResetCode()
		if err != nil {
			t.Fatal(err)
		}
		if len(code) != resetCodeLength {
			t.Fatalf("unexpected length %q", code)
		}
		for _, r := range code {
			if !strings.ContainsRune(resetAlphabet, r) {
				t.Fatalf("unexpected character %q in %q", r, code)
			}
		}
		formatted := formatResetCode(code)
		if NormalizeResetCode(strings.ToLower(formatted)) != code {
			t.Fatalf("normalize(format(%q)) mismatch", code)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Alice@Example.COM "); got != "alice@example.com" {
		t.Fatalf("got %q", got)
	}
}

func TestValidateEmail(t *testing.T) {
	if got, err := ValidateEmail("  Bob@Example.org "); err != nil || got != "bob@example.org" {
		t.Fatalf("got %q %v", got, err)
	}
	for _, bad := range []string{"", "bob", "bob@", "Bob <bob@example.org>", "bob@localhost", "a b@example.org"} {
		if _, err := ValidateEmail(bad); !errors.Is(err, ErrInvalidEmail) {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
