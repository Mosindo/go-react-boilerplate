package geo

import (
	"math"
	"testing"
)

func TestCoarsen(t *testing.T) {
	lat, lon := Coarsen(48.856613, 2.352222)
	if math.Abs(lat-48.86) > 1e-9 || math.Abs(lon-2.35) > 1e-9 {
		t.Fatalf("unexpected coarsened coordinates %f,%f", lat, lon)
	}
}

func TestDistanceKm(t *testing.T) {
	// Paris -> Lyon is roughly 392 km.
	d := DistanceKm(48.8566, 2.3522, 45.7640, 4.8357)
	if d < 385 || d > 400 {
		t.Fatalf("unexpected distance %f", d)
	}
	if DistanceKm(10, 10, 10, 10) != 0 {
		t.Fatal("same point must be 0 km")
	}
}

func TestApproxDistanceKm(t *testing.T) {
	cases := map[float64]int{0: 5, 1.4: 5, 4.9: 5, 7.4: 5, 7.6: 10, 11: 10, 13: 15, 392: 390}
	for in, want := range cases {
		if got := ApproxDistanceKm(in); got != want {
			t.Errorf("ApproxDistanceKm(%v) = %d, want %d", in, got, want)
		}
	}
}

func TestValidCoordinates(t *testing.T) {
	if !ValidCoordinates(0, 0) || ValidCoordinates(91, 0) || ValidCoordinates(0, -181) || ValidCoordinates(math.NaN(), 0) {
		t.Fatal("coordinate validation mismatch")
	}
}
