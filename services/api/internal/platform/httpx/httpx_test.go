package httpx

import "testing"

func TestLimit(t *testing.T) {
	cases := map[string]int{"": 20, "abc": 20, "-1": 20, "0": 20, "5": 5, "500": 50}
	for in, want := range cases {
		if got := Limit(in, 20, 50); got != want {
			t.Errorf("Limit(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestOffset(t *testing.T) {
	if Offset("-3") != 0 || Offset("x") != 0 || Offset("7") != 7 || Offset("99999999") != 10_000 {
		t.Fatal("unexpected offset parsing")
	}
}

func TestIsUUID(t *testing.T) {
	if !IsUUID("123e4567-e89b-12d3-a456-426614174000") {
		t.Fatal("expected valid uuid")
	}
	for _, bad := range []string{"", "123", "123e4567e89b12d3a456426614174000xxxx", "123e4567-e89b-12d3-a456-42661417400g"} {
		if IsUUID(bad) {
			t.Fatalf("expected %q to be invalid", bad)
		}
	}
}
