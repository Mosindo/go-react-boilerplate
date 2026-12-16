package geo

import (
	"math"
	"testing"
)

func TestRoundSnapsToGrid(t *testing.T) {
	if got := Round(48.856613); got != 48.86 {
		t.Fatalf("Round latitude: got %v", got)
	}
	if got := Round(2.352222); got != 2.35 {
		t.Fatalf("Round longitude: got %v", got)
	}
}

func TestValid(t *testing.T) {
	if !Valid(48.85, 2.35) {
		t.Fatal("Paris should be valid")
	}
	if Valid(91, 0) || Valid(0, 181) || Valid(math.NaN(), 0) {
		t.Fatal("out of range coordinates must be rejected")
	}
}

func TestDistanceKm(t *testing.T) {
	// Paris -> Lyon is about 392 km.
	d := DistanceKm(48.8566, 2.3522, 45.7640, 4.8357)
	if d < 385 || d > 400 {
		t.Fatalf("unexpected Paris-Lyon distance %v", d)
	}
	if DistanceKm(10, 10, 10, 10) != 0 {
		t.Fatal("same point should be 0 km")
	}
}

func TestApproxKm(t *testing.T) {
	cases := map[float64]int{0: 1, 0.4: 1, 1.2: 2, 9.9: 10, 11: 15, 23.5: 25, 392.4: 395}
	for input, want := range cases {
		if got := ApproxKm(input); got != want {
			t.Errorf("ApproxKm(%v) = %d, want %d", input, got, want)
		}
	}
}
