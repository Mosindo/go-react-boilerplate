package httpx

import (
	"testing"
	"time"
)

func TestIsUUID(t *testing.T) {
	valid := []string{"123e4567-e89b-12d3-a456-426614174000", "123E4567-E89B-12D3-A456-426614174000"}
	invalid := []string{"", "not-a-uuid", "123e4567e89b12d3a456426614174000", "123e4567-e89b-12d3-a456-42661417400g", "123e4567-e89b-12d3-a456_426614174000"}
	for _, v := range valid {
		if !IsUUID(v) {
			t.Errorf("expected %q to be valid", v)
		}
	}
	for _, v := range invalid {
		if IsUUID(v) {
			t.Errorf("expected %q to be invalid", v)
		}
	}
}

func TestCursorRoundTrip(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 600, time.UTC)
	id := "123e4567-e89b-12d3-a456-426614174000"
	cursor, err := DecodeCursor(EncodeCursor(at, id))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if cursor == nil || !cursor.At.Equal(at) || cursor.ID != id {
		t.Fatalf("unexpected cursor %+v", cursor)
	}
}

func TestDecodeCursorRejectsGarbage(t *testing.T) {
	if c, err := DecodeCursor(""); err != nil || c != nil {
		t.Fatal("empty cursor must decode to nil without error")
	}
	for _, raw := range []string{"%%%", "eyJ0IjoxfQ", "e30"} {
		if _, err := DecodeCursor(raw); err == nil {
			t.Errorf("expected %q to be rejected", raw)
		}
	}
}
