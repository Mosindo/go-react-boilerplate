package discovery

import (
	"testing"
	"time"

	"example.com/api/internal/features/profiles"
)

func TestBuildFeedQuery(t *testing.T) {
	now := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	lat, lon := 48.86, 2.35
	v := Viewer{
		UserID:    "u",
		Birthdate: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
		Latitude:  &lat,
		Longitude: &lon,
		Prefs:     profiles.Preferences{InterestedIn: []string{"man"}, MinAge: 25, MaxAge: 35, MaxDistanceKm: 20},
	}
	q := BuildFeedQuery(v, now, 10)
	if q.ViewerAge != 36 {
		t.Fatalf("unexpected viewer age %d", q.ViewerAge)
	}
	if profiles.AgeAt(q.Latest, now) != 25 || profiles.AgeAt(q.Earliest, now) != 35 {
		t.Fatalf("unexpected birthdate bounds %s %s", q.Earliest, q.Latest)
	}
	if q.MinLat == nil || *q.MaxLat-*q.MinLat < 0.3 || q.MinLon == nil {
		t.Fatalf("expected bounding box, got %+v", q)
	}

	v.Latitude, v.Longitude = nil, nil
	q = BuildFeedQuery(v, now, 10)
	if q.MinLat != nil || q.MinLon != nil {
		t.Fatal("no bounding box without location")
	}

	edge := 179.99
	v.Latitude, v.Longitude = &lat, &edge
	q = BuildFeedQuery(v, now, 10)
	if q.MinLat == nil || q.MinLon != nil {
		t.Fatal("longitude box must be skipped across the antimeridian")
	}
}
