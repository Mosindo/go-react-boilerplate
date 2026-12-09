package geo

import (
	"math"
	"testing"
)

func TestSnap(t *testing.T) {
	if got := Snap(48.856613); math.Abs(got-48.86) > 1e-9 {
		t.Fatalf("got %v", got)
	}
	if got := Snap(-2.294481); math.Abs(got+2.29) > 1e-9 {
		t.Fatalf("got %v", got)
	}
}

func TestHaversineParisLyon(t *testing.T) {
	d := HaversineKm(48.8566, 2.3522, 45.7640, 4.8357)
	if d < 385 || d > 400 {
		t.Fatalf("Paris-Lyon should be ~392 km, got %.1f", d)
	}
}

func TestApproxKm(t *testing.T) {
	cases := map[float64]int{0: 1, 0.4: 1, 1.6: 2, 9.6: 10, 12: 10, 13: 15, 392.4: 390}
	for in, want := range cases {
		if got := ApproxKm(in); got != want {
			t.Errorf("ApproxKm(%v) = %d, want %d", in, got, want)
		}
	}
}

func TestValidCoordinates(t *testing.T) {
	if !ValidCoordinates(45, 120) || ValidCoordinates(91, 0) || ValidCoordinates(0, 181) || ValidCoordinates(math.NaN(), 0) {
		t.Fatal("unexpected coordinate validation")
	}
}
