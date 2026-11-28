package profiles

import (
	"math"
	"testing"
	"time"
)

func TestAge(t *testing.T) {
	now := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		birth string
		want  int
	}{
		{"2008-06-15", 18},
		{"2008-06-16", 17},
		{"1990-01-01", 36},
		{"1990-12-31", 35},
	}
	for _, tc := range cases {
		b, _ := time.Parse("2006-01-02", tc.birth)
		if got := Age(b, now); got != tc.want {
			t.Errorf("Age(%s) = %d, want %d", tc.birth, got, tc.want)
		}
	}
}

func TestSnapCoordinateLimitsPrecision(t *testing.T) {
	got := SnapCoordinate(48.856613)
	if math.Abs(got-48.86) > 1e-9 {
		t.Fatalf("got %v", got)
	}
	// Snapping never moves a point by more than ~0.8 km.
	if d := DistanceKm(48.856613, 2.352222, SnapCoordinate(48.856613), SnapCoordinate(2.352222)); d > 0.8 {
		t.Fatalf("snapping moved point by %.2f km", d)
	}
}

func TestDistanceAndDisplay(t *testing.T) {
	// Paris -> Lyon ~392 km
	d := DistanceKm(48.8566, 2.3522, 45.7640, 4.8357)
	if d < 385 || d > 400 {
		t.Fatalf("unexpected distance %.1f", d)
	}
	cases := map[float64]int{0: 1, 0.4: 1, 1.2: 2, 9.9: 10, 10.1: 15, 23: 25, 392: 395}
	for in, want := range cases {
		if got := DisplayDistanceKm(in); got != want {
			t.Errorf("DisplayDistanceKm(%v)=%d want %d", in, got, want)
		}
	}
}

func TestBoundingBoxContainsRadius(t *testing.T) {
	lat, lng := 48.85, 2.35
	dLat, dLng := BoundingBox(lat, 50)
	if DistanceKm(lat, lng, lat+dLat, lng) < 49.5 || DistanceKm(lat, lng, lat, lng+dLng) < 49.5 {
		t.Fatal("bounding box smaller than radius")
	}
	if _, dLng := BoundingBox(89.999, 50); dLng != 180 {
		t.Fatalf("near the pole longitude filter must be disabled, got %v", dLng)
	}
}

func TestCleanTextAndFirstName(t *testing.T) {
	got, ok := CleanText("  hello\x00world\n\n\n\nbye ", 50, true)
	if !ok || got != "hello world\n\nbye" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
	if _, ok := CleanText("abcdef", 5, false); ok {
		t.Fatal("expected length overflow")
	}
	for name, want := range map[string]bool{"Zoé": true, "Jean-Luc": true, "O'Neil": true, "R2D2": false, "": false, "<script>": false} {
		if ValidFirstName(name) != want {
			t.Errorf("ValidFirstName(%q) != %v", name, want)
		}
	}
}

func TestParseBirthdateAgeGate(t *testing.T) {
	now := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	if _, err := ParseBirthdate("2008-06-16", now); err == nil {
		t.Fatal("17-year-old must be rejected")
	}
	if _, err := ParseBirthdate("2008-06-15", now); err != nil {
		t.Fatalf("18th birthday must be accepted: %v", err)
	}
	if _, err := ParseBirthdate("1900-01-01", now); err == nil {
		t.Fatal("implausible age must be rejected")
	}
	if _, err := ParseBirthdate("15/06/2000", now); err == nil {
		t.Fatal("wrong format must be rejected")
	}
}

func TestValidatePreferences(t *testing.T) {
	yes := true
	ok := UpdatePreferencesRequest{InterestedIn: []string{"woman", "man", "woman"}, AgeMin: 25, AgeMax: 35, MaxDistanceKm: 30, ShowDistance: &yes, Discoverable: &yes}
	prefs, err := ValidatePreferences(ok)
	if err != nil {
		t.Fatal(err)
	}
	if len(prefs.InterestedIn) != 2 {
		t.Fatalf("duplicates should be removed: %v", prefs.InterestedIn)
	}
	bad := []UpdatePreferencesRequest{
		{InterestedIn: []string{}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 10, ShowDistance: &yes, Discoverable: &yes},
		{InterestedIn: []string{"robot"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 10, ShowDistance: &yes, Discoverable: &yes},
		{InterestedIn: []string{"man"}, AgeMin: 17, AgeMax: 30, MaxDistanceKm: 10, ShowDistance: &yes, Discoverable: &yes},
		{InterestedIn: []string{"man"}, AgeMin: 40, AgeMax: 30, MaxDistanceKm: 10, ShowDistance: &yes, Discoverable: &yes},
		{InterestedIn: []string{"man"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 0, ShowDistance: &yes, Discoverable: &yes},
		{InterestedIn: []string{"man"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 10},
	}
	for i, req := range bad {
		if _, err := ValidatePreferences(req); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}
