package auth

import "testing"

func TestValidatePassword(t *testing.T) {
	valid := []string{"Password1", "abcdefg1", "motdepasse2026"}
	for _, p := range valid {
		if err := ValidatePassword(p); err != nil {
			t.Fatalf("expected %q to be valid: %v", p, err)
		}
	}
	invalid := []string{"short1", "onlyletters", "12345678", string(make([]byte, 73))}
	for _, p := range invalid {
		if err := ValidatePassword(p); err == nil {
			t.Fatalf("expected %q to be rejected", p)
		}
	}
}

func TestNormalizeAndValidateEmail(t *testing.T) {
	if got := NormalizeEmail("  Alice@Example.ORG "); got != "alice@example.org" {
		t.Fatalf("unexpected normalized email %q", got)
	}
	for _, e := range []string{"a", "@x.fr", "a@", "a b@x.fr", "a@nodot"} {
		if validEmail(e) {
			t.Fatalf("expected %q to be invalid", e)
		}
	}
}

func TestRandomCodeUsesUnambiguousAlphabet(t *testing.T) {
	code, err := randomCode()
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != resetCodeLength {
		t.Fatalf("unexpected code length %d", len(code))
	}
	for _, ch := range code {
		found := false
		for _, a := range resetCodeAlphabet {
			if ch == a {
				found = true
			}
		}
		if !found {
			t.Fatalf("unexpected character %q in code", ch)
		}
	}
}
