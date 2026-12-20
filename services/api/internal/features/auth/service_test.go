package auth

import "testing"

func TestValidatePassword(t *testing.T) {
	for _, pw := range []string{"short1", "allletters", "12345678", ""} {
		if ValidatePassword("password", pw) == nil {
			t.Errorf("%q should be rejected", pw)
		}
	}
	for _, pw := range []string{"Password1", "motdepasse9", "émoji123"} {
		if err := ValidatePassword("password", pw); err != nil {
			t.Errorf("%q should be accepted: %v", pw, err)
		}
	}
}

func TestNormalizeEmailAndValidation(t *testing.T) {
	if NormalizeEmail("  Ana@Example.COM ") != "ana@example.com" {
		t.Fatal("email must be trimmed and lowercased")
	}
	for _, e := range []string{"ana", "ana@", "Ana <ana@x.io>", "ana@localhost"} {
		if validateEmail(NormalizeEmail(e)) == nil {
			t.Errorf("%q should be rejected", e)
		}
	}
	if validateEmail("ana@meetsme.app") != nil {
		t.Fatal("valid email rejected")
	}
}
