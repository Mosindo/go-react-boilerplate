package httpx

import (
	"testing"
	"time"
)

func TestIsUUID(t *testing.T) {
	cases := map[string]bool{
		"6f1c2b9e-1d2a-4b9b-9a51-0e7f3b2c1a00": true,
		"6F1C2B9E-1D2A-4B9B-9A51-0E7F3B2C1A00": true,
		"6f1c2b9e1d2a4b9b9a510e7f3b2c1a00":     false,
		"6f1c2b9e-1d2a-4b9b-9a51-0e7f3b2c1a0z": false,
		"":                                     false,
		"../../etc/passwd":                     false,
	}
	for input, want := range cases {
		if got := IsUUID(input); got != want {
			t.Errorf("IsUUID(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestLimit(t *testing.T) {
	if v, err := Limit("", 20, 50); err != nil || v != 20 {
		t.Fatalf("default: %d %v", v, err)
	}
	if v, err := Limit("500", 20, 50); err != nil || v != 50 {
		t.Fatalf("clamp: %d %v", v, err)
	}
	for _, bad := range []string{"0", "-1", "abc", "1.5"} {
		if _, err := Limit(bad, 20, 50); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}

func TestCursorRoundTrip(t *testing.T) {
	at := time.Date(2026, 5, 4, 3, 2, 1, 123456789, time.UTC)
	id := "6f1c2b9e-1d2a-4b9b-9a51-0e7f3b2c1a00"
	c, err := DecodeCursor(EncodeCursor(at, id))
	if err != nil || c == nil || !c.At.Equal(at) || c.ID != id {
		t.Fatalf("round trip failed: %+v %v", c, err)
	}
	if c, err := DecodeCursor(""); c != nil || err != nil {
		t.Fatal("empty cursor must be nil")
	}
	for _, bad := range []string{"!!!", "bm90LWEtY3Vyc29y", EncodeCursor(at, "not-a-uuid")} {
		if _, err := DecodeCursor(bad); err == nil {
			t.Errorf("expected %q rejected", bad)
		}
	}
}
