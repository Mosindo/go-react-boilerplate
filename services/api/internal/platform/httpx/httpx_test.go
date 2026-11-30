package httpx

import "testing"

func TestIsUUID(t *testing.T) {
	cases := map[string]bool{
		"6f1c2d3e-4a5b-6c7d-8e9f-0a1b2c3d4e5f": true,
		"6F1C2D3E-4A5B-6C7D-8E9F-0A1B2C3D4E5F": true,
		"6f1c2d3e4a5b6c7d8e9f0a1b2c3d4e5f":     false,
		"6f1c2d3e-4a5b-6c7d-8e9f-0a1b2c3d4e5g": false,
		"../../etc/passwd":                     false,
		"":                                     false,
	}
	for input, want := range cases {
		if got := IsUUID(input); got != want {
			t.Errorf("IsUUID(%q) = %v, want %v", input, got, want)
		}
	}
}
