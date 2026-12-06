package httpx

import "testing"

func TestIsUUID(t *testing.T) {
	cases := map[string]bool{
		"3fa85f64-5717-4562-b3fc-2c963f66afa6": true,
		"3FA85F64-5717-4562-B3FC-2C963F66AFA6": true,
		"3fa85f64571745629b3fc2c963f66afa6":    false,
		"3fa85f64-5717-4562-b3fc-2c963f66afaZ": false,
		"":                                     false,
		"../../etc/passwd":                     false,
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
	if got := Limit("500", 20, 50); got != 50 {
		t.Fatalf("clamped limit: got %d", got)
	}
	if got := Limit("-3", 20, 50); got != 20 {
		t.Fatalf("negative limit: got %d", got)
	}
	if got := Offset("abc", 1000); got != 0 {
		t.Fatalf("invalid offset: got %d", got)
	}
	if got := Offset("5000", 1000); got != 1000 {
		t.Fatalf("clamped offset: got %d", got)
	}
}
