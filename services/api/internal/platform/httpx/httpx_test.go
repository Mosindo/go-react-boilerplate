package httpx

import "testing"

func TestIsUUID(t *testing.T) {
	cases := map[string]bool{
		"0b3c1f7e-58b6-4c43-9a1c-3a1d2b8e9f10": true,
		"0B3C1F7E-58B6-4C43-9A1C-3A1D2B8E9F10": true,
		"0b3c1f7e58b64c439a1c3a1d2b8e9f10":     false,
		"0b3c1f7e-58b6-4c43-9a1c-3a1d2b8e9f1z": false,
		"":                                     false,
	}
	for input, want := range cases {
		if got := IsUUID(input); got != want {
			t.Errorf("IsUUID(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestParseLimit(t *testing.T) {
	if got := ParseLimit("", 20, 50); got != 20 {
		t.Fatalf("default: got %d", got)
	}
	if got := ParseLimit("-3", 20, 50); got != 20 {
		t.Fatalf("negative: got %d", got)
	}
	if got := ParseLimit("500", 20, 50); got != 50 {
		t.Fatalf("cap: got %d", got)
	}
	if got := ParseLimit("7", 20, 50); got != 7 {
		t.Fatalf("value: got %d", got)
	}
}
