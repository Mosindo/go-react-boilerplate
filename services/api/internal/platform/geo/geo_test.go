package geo

import (
	"math"
	"testing"
)

func TestRoundCoordinate(t *testing.T) {
	if got := RoundCoordinate(48.856613); got != 48.86 {
		t.Fatalf("got %v", got)
	}
	if got := RoundCoordinate(-2.352222); got != -2.35 {
		t.Fatalf("got %v", got)
	}
}

func TestDistanceKmParisLyon(t *testing.T) {
	d := DistanceKm(48.8566, 2.3522, 45.7640, 4.8357)
	if math.Abs(d-392) > 5 {
		t.Fatalf("expected ~392 km, got %v", d)
	}
	if DistanceKm(10, 10, 10, 10) != 0 {
		t.Fatal("expected zero distance")
	}
}

func TestDisplayDistanceKm(t *testing.T) {
	cases := map[float64]int{0: 1, 0.4: 1, 1.6: 2, 7.4: 7, 12: 10, 13: 15, 49: 50, 73: 70, 388: 390}
	for in, want := range cases {
		if got := DisplayDistanceKm(in); got != want {
			t.Errorf("DisplayDistanceKm(%v) = %d, want %d", in, got, want)
		}
	}
}

func TestValidCoordinates(t *testing.T) {
	if !ValidCoordinates(0, 0) || ValidCoordinates(91, 0) || ValidCoordinates(0, 181) || ValidCoordinates(math.NaN(), 0) {
		t.Fatal("unexpected validation result")
	}
}
