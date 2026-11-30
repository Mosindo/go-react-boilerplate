package auth

import "testing"

func TestValidatePassword(t *testing.T) {
	cases := map[string]bool{
		"short1":              false,
		"onlyletters":         false,
		"1234567890":          false,
		"Password123":         true,
		"motdepasse-été-2026": true,
	}
	for pw, ok := range cases {
		if got := ValidatePassword(pw) == nil; got != ok {
			t.Errorf("ValidatePassword(%q) ok=%v, want %v", pw, got, ok)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Alice@Example.COM "); got != "alice@example.com" {
		t.Fatalf("unexpected %q", got)
	}
}

func TestRandomCodeAlphabet(t *testing.T) {
	code, err := randomCode()
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != resetCodeLen {
		t.Fatalf("unexpected length %d", len(code))
	}
	for _, ch := range code {
		found := false
		for _, a := range resetAlphabet {
			if ch == a {
				found = true
			}
		}
		if !found {
			t.Fatalf("unexpected character %q", ch)
		}
	}
}

func TestValidateEmail(t *testing.T) {
	if got, err := ValidateEmail("  Alice@Example.COM "); err != nil || got != "alice@example.com" {
		t.Fatalf("unexpected %q %v", got, err)
	}
	for _, bad := range []string{"", "alice", "alice@", "@example.com", "a b@example.com", "alice@localhost", "Alice <alice@example.com>"} {
		if _, err := ValidateEmail(bad); err == nil {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
}
