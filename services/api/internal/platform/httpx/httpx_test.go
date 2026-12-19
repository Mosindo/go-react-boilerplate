package httpx

import "testing"

func TestIsUUID(t *testing.T) {
	cases := map[string]bool{
		"7c9e6679-7425-40de-944b-e07fc1f90ae7": true,
		"7C9E6679-7425-40DE-944B-E07FC1F90AE7": true,
		"7c9e6679742540de944be07fc1f90ae7":     false,
		"7c9e6679-7425-40de-944b-e07fc1f90ae":  false,
		"zc9e6679-7425-40de-944b-e07fc1f90ae7": false,
		"":                                     false,
	}
	for input, want := range cases {
		if got := IsUUID(input); got != want {
			t.Errorf("IsUUID(%q) = %v, want %v", input, got, want)
		}
	}
}
