package discovery

import (
	"testing"
	"time"
)

func ptr(v float64) *float64 { return &v }

func TestRankerPrefersReciprocityAffinityAndProximity(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	old := now.Add(-60 * 24 * time.Hour)
	candidates := []Candidate{
		{UserID: "far-inactive", LastActiveAt: now.Add(-30 * 24 * time.Hour), CreatedAt: old, DistanceKm: ptr(49)},
		{UserID: "close-active", LastActiveAt: now.Add(-time.Hour), CreatedAt: old, DistanceKm: ptr(2), SharedInterests: 2},
		{UserID: "liked-me", LastActiveAt: now.Add(-48 * time.Hour), CreatedAt: old, DistanceKm: ptr(20), LikedViewer: true},
	}
	ranked := DefaultRanker{}.Rank("viewer", 50, candidates, now)
	if ranked[0].UserID != "liked-me" {
		t.Fatalf("someone who liked the viewer should rank first, got %s", ranked[0].UserID)
	}
	if ranked[2].UserID != "far-inactive" {
		t.Fatalf("far inactive profile should rank last, got %s", ranked[2].UserID)
	}
}

func TestJitterIsDeterministicAndBounded(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	a := jitter("v", "c", now)
	if a != jitter("v", "c", now.Add(time.Hour)) {
		t.Fatal("jitter must be stable within a day")
	}
	if a < 0 || a >= 0.5 {
		t.Fatalf("jitter out of range: %v", a)
	}
}
