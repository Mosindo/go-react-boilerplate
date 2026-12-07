package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	for _, ok := range []string{"Password1", "motdepasse9", "éèàùç123"} {
		if err := ValidatePassword(ok); err != nil {
			t.Errorf("%q should be accepted: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "short1", "onlyletters", "12345678", strings.Repeat("a1", 40)} {
		if err := ValidatePassword(bad); !errors.Is(err, ErrWeakPassword) {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestResetCodeFormat(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		code, err := generateResetCode()
		if err != nil {
			t.Fatal(err)
		}
		if len(code) != resetCodeLength || strings.Trim(code, resetCodeAlphabet) != "" {
			t.Fatalf("unexpected code %q", code)
		}
		seen[code] = true
	}
	if len(seen) < 49 {
		t.Fatal("codes should be random")
	}
	if normalizeResetCode(" abcd efgh ") != "ABCDEFGH" {
		t.Fatal("codes must be normalized")
	}
}

func TestValidEmail(t *testing.T) {
	for _, ok := range []string{"a@b.fr", "first.last+tag@mail.example.org"} {
		if !ValidEmail(ok) {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"", "nope", "a@b", "Name <a@b.fr>", "a b@c.fr", "@b.fr"} {
		if ValidEmail(bad) {
			t.Errorf("%q should be invalid", bad)
		}
	}
}
