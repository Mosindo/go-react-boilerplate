package auth

import (
	"strings"
	"testing"
)

func TestValidEmail(t *testing.T) {
	for _, e := range []string{"a@b.co", "first.last+tag@example.org"} {
		if !ValidEmail(e) {
			t.Errorf("expected %q to be valid", e)
		}
	}
	for _, e := range []string{"", "plain", "a@b", "a@b.", "Bob <bob@x.io>", "a b@c.io", strings.Repeat("a", 250) + "@x.io"} {
		if ValidEmail(e) {
			t.Errorf("expected %q to be invalid", e)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	for _, p := range []string{"Sunlight42", "12345678a", "émeraude9"} {
		if err := ValidatePassword(p); err != nil {
			t.Errorf("expected %q to be accepted: %v", p, err)
		}
	}
	for _, p := range []string{"short1", "onlyletters", "1234567890", strings.Repeat("a1", 37)} {
		if err := ValidatePassword(p); err == nil {
			t.Errorf("expected %q to be rejected", p)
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
		if len(code) != resetCodeLength {
			t.Fatalf("unexpected length %q", code)
		}
		for _, r := range code {
			if !strings.ContainsRune(resetCodeAlphabet, r) {
				t.Fatalf("unexpected character in %q", code)
			}
		}
		seen[code] = true
	}
	if len(seen) < 49 {
		t.Fatal("reset codes should be random")
	}
}
