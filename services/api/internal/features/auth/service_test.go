package auth

import (
	"testing"

	"example.com/api/internal/platform/middleware"
)

func TestValidatePassword(t *testing.T) {
	cases := map[string]bool{
		"short1":          false,
		"onlyletters":     false,
		"1234567890":      false,
		"Password123":     true,
		"motdepasse2026é": true,
	}
	for pw, ok := range cases {
		if err := ValidatePassword(pw); (err == nil) != ok {
			t.Errorf("ValidatePassword(%q) err=%v, want ok=%v", pw, err, ok)
		}
	}
}

func TestValidEmail(t *testing.T) {
	for email, want := range map[string]bool{
		"alice@example.com":       true,
		"a.b+tag@sub.example.org": true,
		"Alice <a@example.com>":   false,
		"no-at-sign":              false,
		"a@localhost":             false,
		"a@example.":              false,
		"":                        false,
	} {
		if got := ValidEmail(email); got != want {
			t.Errorf("ValidEmail(%q)=%v want %v", email, got, want)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Alice@Example.COM "); got != "alice@example.com" {
		t.Fatalf("got %q", got)
	}
}

func TestAccessTokenIsHS256WithExpiry(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	token, err := signAccessToken(secret, "user-1", "session-1")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := middleware.ParseAccessToken(secret, token)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.UserID != "user-1" || claims.SessionID != "session-1" {
		t.Fatalf("unexpected claims %+v", claims)
	}
	if _, err := middleware.ParseAccessToken([]byte("another-secret-another-secret-xx"), token); err == nil {
		t.Fatal("token signed with another secret must be rejected")
	}
	// alg=none token must be rejected.
	none := "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1aWQiOiJ1Iiwic2lkIjoicyIsImV4cCI6NDEwMjQ0NDgwMH0."
	if _, err := middleware.ParseAccessToken(secret, none); err == nil {
		t.Fatal("alg=none must be rejected")
	}
}

func TestRandomDigits(t *testing.T) {
	code, err := randomDigits(6)
	if err != nil || len(code) != 6 {
		t.Fatalf("code=%q err=%v", code, err)
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			t.Fatalf("non digit in %q", code)
		}
	}
}
