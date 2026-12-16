package auth

import "testing"

func TestValidatePassword(t *testing.T) {
	valid := []string{"Password1", "abcdefg1", "mot de passe 9"}
	for _, p := range valid {
		if err := ValidatePassword(p); err != nil {
			t.Errorf("%q should be valid: %v", p, err)
		}
	}
	invalid := []string{"", "short1", "onlyletters", "12345678", string(make([]byte, 73))}
	for _, p := range invalid {
		if err := ValidatePassword(p); err == nil {
			t.Errorf("%q should be rejected", p)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Alice@Example.COM "); got != "alice@example.com" {
		t.Fatalf("unexpected normalized email %q", got)
	}
}

func TestRandomCodeAlphabet(t *testing.T) {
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
			t.Fatalf("unexpected character %q in %s", ch, code)
		}
	}
}

func TestValidateEmail(t *testing.T) {
	got, err := ValidateEmail("  Alice@Example.COM ")
	if err != nil || got != "alice@example.com" {
		t.Fatalf("unexpected %q %v", got, err)
	}
	for _, bad := range []string{"", "alice", "alice@localhost", "Alice <alice@example.com>", "a@b@c.com", "@example.com"} {
		if _, err := ValidateEmail(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
