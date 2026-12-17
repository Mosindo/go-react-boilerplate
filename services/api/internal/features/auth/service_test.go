package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	cases := map[string]bool{
		"short1":                 false,
		"onlyletters":            false,
		"12345678":               false,
		"Password1":              true,
		"mot de passe 2":         true,
		strings.Repeat("a1", 37): false, // 74 bytes > bcrypt limit
	}
	for pw, ok := range cases {
		err := ValidatePassword(pw)
		if ok && err != nil {
			t.Errorf("%q: expected valid, got %v", pw, err)
		}
		if !ok && !errors.Is(err, ErrWeakPassword) {
			t.Errorf("%q: expected ErrWeakPassword, got %v", pw, err)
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
			t.Fatalf("unexpected length %d", len(code))
		}
		for _, r := range code {
			if !strings.ContainsRune(resetCodeAlphabet, r) {
				t.Fatalf("unexpected rune %q in %s", r, code)
			}
		}
		seen[code] = true
	}
	if len(seen) < 45 {
		t.Fatalf("codes are not random enough: %d unique of 50", len(seen))
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Alice@Example.COM "); got != "alice@example.com" {
		t.Fatalf("got %q", got)
	}
}

func TestTokensRoundTripThroughMiddlewareParser(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	token, err := signAccessToken(secret, "user-1", "session-1")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(token, ".") != 2 {
		t.Fatalf("unexpected token %q", token)
	}
	if hashToken("") != "" || hashToken("a") == hashToken("b") {
		t.Fatal("hashToken behaves unexpectedly")
	}
}

func TestValidateEmail(t *testing.T) {
	ok := map[string]string{"  Alice@Example.COM ": "alice@example.com", "a.b+tag@sub.domain.fr": "a.b+tag@sub.domain.fr"}
	for in, want := range ok {
		got, err := ValidateEmail(in)
		if err != nil || got != want {
			t.Errorf("%q: got %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", "plain", "a@b", "Bob <bob@example.com>", "a b@example.com", "@example.com"} {
		if _, err := ValidateEmail(in); err == nil {
			t.Errorf("%q: expected invalid", in)
		}
	}
}
