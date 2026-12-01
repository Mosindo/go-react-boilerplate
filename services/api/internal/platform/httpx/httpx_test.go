package httpx

import "testing"

func TestIsUUID(t *testing.T) {
	cases := map[string]bool{
		"3f1c2a4e-1b2c-4d5e-8f90-123456789abc": true,
		"3F1C2A4E-1B2C-4D5E-8F90-123456789ABC": true,
		"3f1c2a4e1b2c4d5e8f90123456789abc":     false,
		"3f1c2a4e-1b2c-4d5e-8f90-123456789abz": false,
		"":                                     false,
		"../../etc/passwd":                     false,
	}
	for input, want := range cases {
		if got := IsUUID(input); got != want {
			t.Errorf("IsUUID(%q) = %v, want %v", input, got, want)
		}
	}
}
