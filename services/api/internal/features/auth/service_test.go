package auth

import (
	"errors"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	valid := []string{"Password1", "motdepasse9", "émile2024x"}
	for _, p := range valid {
		if err := ValidatePassword(p); err != nil {
			t.Errorf("%q should be valid: %v", p, err)
		}
	}
	invalid := []string{"", "short1", "onlyletters", "12345678", string(make([]byte, 73))}
	for _, p := range invalid {
		if err := ValidatePassword(p); !errors.Is(err, ErrWeakPassword) {
			t.Errorf("%q should be rejected", p)
		}
	}
}

func TestEmailHelpers(t *testing.T) {
	if got := NormalizeEmail("  Alice@Example.COM "); got != "alice@example.com" {
		t.Fatalf("unexpected normalization %q", got)
	}
	for _, e := range []string{"a@b.co", "first.last@domain.fr"} {
		if !looksLikeEmail(e) {
			t.Errorf("%q should look like an email", e)
		}
	}
	for _, e := range []string{"", "nope", "@x.fr", "a@", "a@nodot", "a b@c.fr"} {
		if looksLikeEmail(e) {
			t.Errorf("%q should be rejected", e)
		}
	}
}

func TestResetCodes(t *testing.T) {
	code, err := generateResetCode()
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != resetCodeLength || NormalizeResetCode(code) != code {
		t.Fatalf("unexpected code %q", code)
	}
	if got := NormalizeResetCode(" abcd-efgh "); got != "ABCDEFGH" {
		t.Fatalf("unexpected normalized code %q", got)
	}
	if hashResetCode("u1", code) == hashResetCode("u2", code) {
		t.Fatalf("reset code hash must be bound to the user")
	}
}
