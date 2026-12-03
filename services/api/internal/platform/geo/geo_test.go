package geo

import (
	"math"
	"testing"
)

func TestRoundCoordinate(t *testing.T) {
	if got := RoundCoordinate(48.856613); got != 48.86 {
		t.Fatalf("got %v", got)
	}
	if got := RoundCoordinate(-2.35222); got != -2.35 {
		t.Fatalf("got %v", got)
	}
}

func TestDistanceKm(t *testing.T) {
	// Paris -> Lyon is roughly 392 km.
	d := DistanceKm(48.8566, 2.3522, 45.7640, 4.8357)
	if math.Abs(d-392) > 5 {
		t.Fatalf("unexpected distance %v", d)
	}
}

func TestDisplayDistanceKm(t *testing.T) {
	cases := map[float64]int{0: 2, 1.2: 2, 2.1: 5, 7: 10, 9.9: 10, 11: 15, 49: 50, 51: 60, 120.5: 130}
	for in, want := range cases {
		if got := DisplayDistanceKm(in); got != want {
			t.Errorf("DisplayDistanceKm(%v) = %d, want %d", in, got, want)
		}
	}
}

func TestValidCoordinates(t *testing.T) {
	if !ValidCoordinates(0, 0) || ValidCoordinates(91, 0) || ValidCoordinates(0, -181) || ValidCoordinates(math.NaN(), 0) {
		t.Fatal("coordinate validation is wrong")
	}
}
