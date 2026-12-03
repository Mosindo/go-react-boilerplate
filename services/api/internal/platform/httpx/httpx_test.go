package httpx

import "testing"

func TestIsUUID(t *testing.T) {
	cases := map[string]bool{
		"3f1c2a3e-1b2c-4d5e-8f90-a1b2c3d4e5f6": true,
		"3F1C2A3E-1B2C-4D5E-8F90-A1B2C3D4E5F6": true,
		"3f1c2a3e1b2c4d5e8f90a1b2c3d4e5f6":     false,
		"3f1c2a3e-1b2c-4d5e-8f90-a1b2c3d4e5fz": false,
		"":                                     false,
		"'; DROP TABLE users; --":              false,
	}
	for input, want := range cases {
		if got := IsUUID(input); got != want {
			t.Errorf("IsUUID(%q) = %v, want %v", input, got, want)
		}
	}
}
