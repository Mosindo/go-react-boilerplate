package httpx

import "testing"

func TestIsUUID(t *testing.T) {
	cases := map[string]bool{
		"6f1c1f9e-1b2a-4c3d-8e9f-0a1b2c3d4e5f": true,
		"6F1C1F9E-1B2A-4C3D-8E9F-0A1B2C3D4E5F": true,
		"6f1c1f9e1b2a4c3d8e9f0a1b2c3d4e5f":     false,
		"6f1c1f9e-1b2a-4c3d-8e9f-0a1b2c3d4e5g": false,
		"":                                     false,
		"../../etc/passwd":                     false,
	}
	for input, want := range cases {
		if got := IsUUID(input); got != want {
			t.Errorf("IsUUID(%q) = %v, want %v", input, got, want)
		}
	}
}
