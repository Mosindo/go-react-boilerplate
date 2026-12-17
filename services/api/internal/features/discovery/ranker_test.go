package discovery

import (
	"testing"
	"time"
)

func TestHeuristicRankerPrefersReciprocityActivityAndProximity(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	old := now.AddDate(0, -6, 0)
	cands := []Candidate{
		{UserID: "far-inactive", DistanceKm: 45, MaxDistanceKm: 50, LastActiveAt: now.AddDate(0, 0, -30), CreatedAt: old},
		{UserID: "near-active", DistanceKm: 2, MaxDistanceKm: 50, LastActiveAt: now.Add(-time.Hour), CreatedAt: old},
		{UserID: "liked-me", DistanceKm: 30, MaxDistanceKm: 50, LastActiveAt: now.AddDate(0, 0, -1), CreatedAt: old, LikedViewer: true},
		{UserID: "shared", DistanceKm: 10, MaxDistanceKm: 50, LastActiveAt: now.AddDate(0, 0, -1), CreatedAt: old, SharedInterests: 5},
	}
	ranked := HeuristicRanker{}.Rank(cands, now)
	want := []string{"liked-me", "shared", "near-active", "far-inactive"}
	for i, id := range want {
		if ranked[i].UserID != id {
			t.Fatalf("position %d: want %s got %s (full: %+v)", i, id, ranked[i].UserID, ranked)
		}
	}
	if cands[0].UserID != "far-inactive" {
		t.Fatal("Rank must not mutate its input")
	}
}

func TestHeuristicRankerIsDeterministicOnTies(t *testing.T) {
	now := time.Now()
	c := Candidate{LastActiveAt: now, CreatedAt: now.AddDate(-1, 0, 0), MaxDistanceKm: 10, DistanceKm: 5}
	a, b := c, c
	a.UserID, b.UserID = "b", "a"
	ranked := HeuristicRanker{}.Rank([]Candidate{a, b}, now)
	if ranked[0].UserID != "a" {
		t.Fatalf("expected tie broken by id, got %s", ranked[0].UserID)
	}
}
