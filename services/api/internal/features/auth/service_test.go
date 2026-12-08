package auth

import "testing"

func TestValidatePassword(t *testing.T) {
	valid := []string{"abcdefg1", "Sup3rSecret!", "motdepasse9é"}
	invalid := []string{"short1", "onlyletters", "1234567890", string(make([]byte, 80))}
	for _, p := range valid {
		if err := ValidatePassword(p); err != nil {
			t.Errorf("expected %q to be valid: %v", p, err)
		}
	}
	for _, p := range invalid {
		if err := ValidatePassword(p); err == nil {
			t.Errorf("expected %q to be rejected", p)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Alice@Example.COM "); got != "alice@example.com" {
		t.Fatalf("unexpected %q", got)
	}
}

func TestGenerateNumericCode(t *testing.T) {
	code, err := generateNumericCode(6)
	if err != nil || len(code) != 6 {
		t.Fatalf("unexpected code %q %v", code, err)
	}
	for _, ch := range code {
		if ch < '0' || ch > '9' {
			t.Fatalf("non digit in %q", code)
		}
	}
}

func TestValidateEmail(t *testing.T) {
	good := map[string]string{" Bob@Mail.com ": "bob@mail.com", "a.b+c@sub.example.org": "a.b+c@sub.example.org"}
	for in, want := range good {
		got, err := ValidateEmail(in)
		if err != nil || got != want {
			t.Errorf("ValidateEmail(%q) = %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "plain", "a@b", "Bob <bob@mail.com>", "a@b.", "@mail.com", "a b@mail.com"} {
		if _, err := ValidateEmail(in); err == nil {
			t.Errorf("expected %q to be rejected", in)
		}
	}
}
