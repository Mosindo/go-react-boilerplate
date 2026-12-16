package httpx

import "testing"

func TestIsUUID(t *testing.T) {
	cases := map[string]bool{
		"6f1c2a4e-9b7d-4c1e-8f2a-0123456789ab": true,
		"6F1C2A4E-9B7D-4C1E-8F2A-0123456789AB": true,
		"6f1c2a4e9b7d4c1e8f2a0123456789ab":     false,
		"../../etc/passwd":                     false,
		"6f1c2a4e-9b7d-4c1e-8f2a-0123456789ag": false,
		"":                                     false,
	}
	for input, want := range cases {
		if got := IsUUID(input); got != want {
			t.Errorf("IsUUID(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestLimitAndOffset(t *testing.T) {
	if got := Limit("", 20, 50); got != 20 {
		t.Fatalf("default limit: got %d", got)
	}
	if got := Limit("-3", 20, 50); got != 20 {
		t.Fatalf("negative limit: got %d", got)
	}
	if got := Limit("500", 20, 50); got != 50 {
		t.Fatalf("capped limit: got %d", got)
	}
	if got := Offset("abc"); got != 0 {
		t.Fatalf("invalid offset: got %d", got)
	}
	if got := Offset("99999999"); got != 10_000 {
		t.Fatalf("capped offset: got %d", got)
	}
}
