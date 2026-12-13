package auth

import "testing"

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail("  Alice.Doe@Example.COM ")
	if err != nil || got != "alice.doe@example.com" {
		t.Fatalf("got %q %v", got, err)
	}
	for _, bad := range []string{"", "alice", "alice@", "@example.com", "Alice <alice@example.com>", "alice@localhost", "a b@example.com"} {
		if _, err := NormalizeEmail(bad); err == nil {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	for _, ok := range []string{"Password1", "abcdefg1", "motdepasse9é"} {
		if err := ValidatePassword(ok); err != nil {
			t.Errorf("expected %q accepted: %v", ok, err)
		}
	}
	long := make([]byte, 73)
	for i := range long {
		long[i] = 'a'
	}
	long[0] = '1'
	for _, bad := range []string{"short1", "onlyletters", "12345678", string(long)} {
		if err := ValidatePassword(bad); err == nil {
			t.Errorf("expected %q rejected", bad)
		}
	}
}

func TestRandomDigitsAndHash(t *testing.T) {
	code, err := randomDigits(8)
	if err != nil || len(code) != 8 {
		t.Fatalf("bad code %q %v", code, err)
	}
	for _, ch := range code {
		if ch < '0' || ch > '9' {
			t.Fatalf("non digit in %q", code)
		}
	}
	if hashResetCode("u1", code) == hashResetCode("u2", code) {
		t.Fatal("reset code hash must be bound to the user")
	}
	if hashToken("") != "" {
		t.Fatal("empty token must hash to empty string")
	}
}
