package geo

import (
	"math"
	"testing"
	"time"
)

func TestCoarsenRoundsToTwoDecimals(t *testing.T) {
	if got := Coarsen(48.856613); got != 48.86 {
		t.Fatalf("expected 48.86, got %v", got)
	}
	if got := Coarsen(-2.354499); got != -2.35 {
		t.Fatalf("expected -2.35, got %v", got)
	}
}

func TestHaversineParisLyon(t *testing.T) {
	d := HaversineKm(48.8566, 2.3522, 45.7640, 4.8357)
	if math.Abs(d-392) > 5 {
		t.Fatalf("expected ~392 km, got %.1f", d)
	}
}

func TestApproximateKm(t *testing.T) {
	cases := map[float64]int{0: 1, 1.2: 1, 3.4: 3, 9.6: 10, 12: 10, 13: 15, 101: 100}
	for in, want := range cases {
		if got := ApproximateKm(in); got != want {
			t.Fatalf("ApproximateKm(%v) = %d, want %d", in, got, want)
		}
	}
}

func TestAge(t *testing.T) {
	birth := time.Date(2000, 6, 15, 0, 0, 0, 0, time.UTC)
	if got := Age(birth, time.Date(2018, 6, 14, 0, 0, 0, 0, time.UTC)); got != 17 {
		t.Fatalf("expected 17 the day before birthday, got %d", got)
	}
	if got := Age(birth, time.Date(2018, 6, 15, 0, 0, 0, 0, time.UTC)); got != 18 {
		t.Fatalf("expected 18 on birthday, got %d", got)
	}
}

func TestValidCoordinates(t *testing.T) {
	if ValidCoordinates(91, 0) || ValidCoordinates(0, 181) || ValidCoordinates(math.NaN(), 0) {
		t.Fatal("expected invalid coordinates to be rejected")
	}
	if !ValidCoordinates(48.85, 2.35) {
		t.Fatal("expected valid coordinates")
	}
}
