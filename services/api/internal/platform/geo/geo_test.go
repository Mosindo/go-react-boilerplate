package geo

import (
	"math"
	"testing"
)

func TestRoundCoordinate(t *testing.T) {
	if got := RoundCoordinate(48.856613); got != 48.86 {
		t.Fatalf("got %v", got)
	}
	if got := RoundCoordinate(-2.294481); got != -2.29 {
		t.Fatalf("got %v", got)
	}
}

func TestDistanceKm(t *testing.T) {
	// Paris -> Lyon is ~392 km.
	d := DistanceKm(48.8566, 2.3522, 45.7640, 4.8357)
	if math.Abs(d-392) > 5 {
		t.Fatalf("unexpected distance %v", d)
	}
	if DistanceKm(1, 1, 1, 1) != 0 {
		t.Fatal("same point must be 0")
	}
}

func TestApproximateDistanceKm(t *testing.T) {
	cases := map[float64]int{0: 1, 1.9: 1, 2.4: 2, 9.6: 10, 12: 10, 13: 15, 391.7: 390}
	for in, want := range cases {
		if got := ApproximateDistanceKm(in); got != want {
			t.Errorf("ApproximateDistanceKm(%v) = %d, want %d", in, got, want)
		}
	}
}

func TestValidCoordinates(t *testing.T) {
	if !ValidCoordinates(48.8, 2.3) || ValidCoordinates(91, 0) || ValidCoordinates(0, -181) || ValidCoordinates(math.NaN(), 0) {
		t.Fatal("unexpected coordinate validation result")
	}
}
