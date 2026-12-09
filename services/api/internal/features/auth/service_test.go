package auth

import (
	"strings"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail("  Alice@Example.COM ")
	if err != nil || got != "alice@example.com" {
		t.Fatalf("got %q, %v", got, err)
	}
	for _, bad := range []string{"", "alice", "alice@", "@example.com", "Alice <alice@example.com>", "alice@localhost", strings.Repeat("a", 250) + "@x.io"} {
		if _, err := NormalizeEmail(bad); err == nil {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("abcdefg1"); err != nil {
		t.Fatalf("expected valid password: %v", err)
	}
	cases := map[string]error{
		"short1":                 ErrWeakPassword,
		"onlyletters":            ErrWeakPassword,
		"1234567890":             ErrWeakPassword,
		strings.Repeat("a1", 37): ErrPasswordTooLong,
	}
	for pw, want := range cases {
		if err := ValidatePassword(pw); err != want {
			t.Errorf("%q: got %v want %v", pw, err, want)
		}
	}
}

func TestResetCodeFormat(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		code, err := GenerateResetCode()
		if err != nil {
			t.Fatal(err)
		}
		if len(code) != resetCodeLength+1 || code[5] != '-' {
			t.Fatalf("unexpected code format %q", code)
		}
		if NormalizeResetCode(strings.ToLower(code)) != strings.ReplaceAll(code, "-", "") {
			t.Fatalf("normalisation should be case and separator insensitive for %q", code)
		}
		seen[code] = true
	}
	if len(seen) < 50 {
		t.Fatal("codes should be random")
	}
	if NormalizeResetCode(" abcde fghjk ") != "ABCDEFGHJK" {
		t.Fatal("normalisation should drop spaces")
	}
}
