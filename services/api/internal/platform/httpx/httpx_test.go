package httpx

import (
	"testing"
	"time"
)

func TestIsUUID(t *testing.T) {
	cases := map[string]bool{
		"6f1c2a4e-8b7d-4c1e-9a3f-2b5d7e9f0a1c": true,
		"6F1C2A4E-8B7D-4C1E-9A3F-2B5D7E9F0A1C": true,
		"6f1c2a4e8b7d4c1e9a3f2b5d7e9f0a1c":     false,
		"6f1c2a4e-8b7d-4c1e-9a3f-2b5d7e9f0a1z": false,
		"":                                     false,
		"../../etc/passwd":                     false,
	}
	for input, want := range cases {
		if got := IsUUID(input); got != want {
			t.Errorf("IsUUID(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestCursorRoundTrip(t *testing.T) {
	at := time.Date(2026, 3, 4, 5, 6, 7, 891011, time.UTC)
	id := "6f1c2a4e-8b7d-4c1e-9a3f-2b5d7e9f0a1c"
	decoded, err := DecodeCursor(EncodeCursor(at, id))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !decoded.At.Equal(at) || decoded.ID != id {
		t.Fatalf("round trip mismatch: %+v", decoded)
	}

	if c, err := DecodeCursor(""); err != nil || c != nil {
		t.Fatalf("empty cursor should be nil, got %+v %v", c, err)
	}
	for _, bad := range []string{"%%%", "bm9waXBl", EncodeCursor(at, "not-a-uuid")} {
		if _, err := DecodeCursor(bad); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}
