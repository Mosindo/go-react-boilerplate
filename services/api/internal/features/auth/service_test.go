package auth

import "testing"

func TestValidatePassword(t *testing.T) {
	for _, ok := range []string{"Password1", "motdepasse9", "Ünïcødé123"} {
		if ValidatePassword(ok) != nil {
			t.Errorf("%q should be accepted", ok)
		}
	}
	for _, bad := range []string{"", "short1", "onlyletters", "12345678", string(make([]byte, 129))} {
		if ValidatePassword(bad) == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestEmailNormalisationAndValidation(t *testing.T) {
	if got := NormalizeEmail("  Alice@Example.COM "); got != "alice@example.com" {
		t.Fatalf("unexpected normalisation %q", got)
	}
	for _, ok := range []string{"a@b.co", "first.last+tag@sub.example.org"} {
		if !ValidEmail(ok) {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"", "nope", "a@b", "Alice <a@b.co>", "a@b.co, c@d.co", "@b.co"} {
		if ValidEmail(bad) {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func TestHashTokenIsStableAndTrimmed(t *testing.T) {
	if hashToken(" abc ") != hashToken("abc") || hashToken("abc") == hashToken("abd") {
		t.Fatal("hashToken mismatch")
	}
	code, err := randomDigits(6)
	if err != nil || len(code) != 6 {
		t.Fatalf("unexpected code %q %v", code, err)
	}
}
