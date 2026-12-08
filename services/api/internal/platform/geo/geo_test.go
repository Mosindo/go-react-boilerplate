package geo

import (
	"math"
	"testing"
)

func TestSnapRoundsToGrid(t *testing.T) {
	lat, lng := Snap(48.856613, 2.352222)
	if math.Abs(lat-48.86) > 1e-9 || math.Abs(lng-2.35) > 1e-9 {
		t.Fatalf("unexpected snapped coords: %v,%v", lat, lng)
	}
}

func TestDistanceKmParisLyon(t *testing.T) {
	d := DistanceKm(48.8566, 2.3522, 45.7640, 4.8357)
	if d < 385 || d > 395 {
		t.Fatalf("expected ~392km, got %v", d)
	}
}

func TestDisplayKmHasFloor(t *testing.T) {
	if DisplayKm(0.2) != MinDisplayKm {
		t.Fatal("expected floor")
	}
	if DisplayKm(12.6) != 13 {
		t.Fatal("expected rounding")
	}
}

func TestValid(t *testing.T) {
	if Valid(91, 0) || Valid(0, 181) || Valid(math.NaN(), 0) {
		t.Fatal("expected invalid")
	}
	if !Valid(-33.86, 151.2) {
		t.Fatal("expected valid")
	}
}
