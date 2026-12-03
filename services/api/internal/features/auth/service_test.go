package auth

import (
	"strings"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	for _, ok := range []string{"Password1", "motdepasse9", "12345abc"} {
		if err := ValidatePassword(ok); err != nil {
			t.Errorf("%q should be accepted", ok)
		}
	}
	for _, bad := range []string{"short1", "onlyletters", "1234567890", strings.Repeat("a1", 37)} {
		if err := ValidatePassword(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestResetCodes(t *testing.T) {
	code, err := generateResetCode()
	if err != nil || len(code) != resetCodeLength {
		t.Fatalf("bad code %q %v", code, err)
	}
	for _, r := range code {
		if !strings.ContainsRune(resetAlphabet, r) {
			t.Fatalf("unexpected rune %q", r)
		}
	}
	if NormalizeResetCode(" abcd-ef 23 ") != "ABCDEF23" {
		t.Fatal("normalisation failed")
	}
	if hashResetCode("u1", "ABC") == hashResetCode("u2", "ABC") {
		t.Fatal("hash must be bound to the user")
	}
}

func TestNormalizeEmail(t *testing.T) {
	if NormalizeEmail("  Alice@Example.COM ") != "alice@example.com" {
		t.Fatal("email must be trimmed and lowercased")
	}
}

func TestValidateEmail(t *testing.T) {
	for _, ok := range []string{"alice@example.com", "a.b+tag@sub.example.fr"} {
		if err := ValidateEmail(ok); err != nil {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"", "alice", "alice@", "@example.com", "alice@localhost", "Alice <alice@example.com>", "a b@example.com", "élodie@example.com"} {
		if err := ValidateEmail(bad); err == nil {
			t.Errorf("%q should be invalid", bad)
		}
	}
}
