package auth

import "testing"

func TestValidatePassword(t *testing.T) {
	for pw, ok := range map[string]bool{
		"Password123": true,
		"motdepasse9": true,
		"short1":      false,
		"onlyletters": false,
		"1234567890":  false,
	} {
		if got := ValidatePassword(pw) == nil; got != ok {
			t.Errorf("ValidatePassword(%q) ok=%v, want %v", pw, got, ok)
		}
	}
}

func TestValidEmail(t *testing.T) {
	for email, ok := range map[string]bool{
		"lea@example.org":      true,
		"a.b+tag@sub.dom.fr":   true,
		"no-at-sign":           false,
		"x@localhost":          false,
		"Name <a@b.fr>":        false,
		"a@b.fr\r\nBcc: z@z.z": false,
	} {
		if got := ValidEmail(normalizeEmail(email)); got != ok {
			t.Errorf("ValidEmail(%q) = %v, want %v", email, got, ok)
		}
	}
}

func TestResetCodeFormat(t *testing.T) {
	code, err := generateResetCode()
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != resetCodeLength {
		t.Fatalf("unexpected code length %d", len(code))
	}
	for _, r := range code {
		found := false
		for _, a := range resetCodeAlphabet {
			if r == a {
				found = true
			}
		}
		if !found {
			t.Fatalf("unexpected character %q", r)
		}
	}
}
