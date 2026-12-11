package discovery

import (
	"testing"
	"time"
)

func TestWeightedRankerPrefersCloseActiveCompatibleProfiles(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	old := now.Add(-60 * 24 * time.Hour)
	candidates := []Candidate{
		{UserID: "far-inactive", DistanceKm: 45, SharedInterests: 0, LastActiveAt: old, ProfileCreated: old, PhotoCount: 1},
		{UserID: "close-active-shared", DistanceKm: 2, SharedInterests: 3, LastActiveAt: now, ProfileCreated: old, PhotoCount: 4, BioLength: 150},
		{UserID: "close-inactive", DistanceKm: 2, SharedInterests: 0, LastActiveAt: old, ProfileCreated: old, PhotoCount: 1},
	}
	ranked := DefaultRanker().Rank(candidates, 50, now)
	if ranked[0].UserID != "close-active-shared" {
		t.Fatalf("expected best candidate first, got %s", ranked[0].UserID)
	}
	if ranked[2].UserID != "far-inactive" {
		t.Fatalf("expected worst candidate last, got %s", ranked[2].UserID)
	}
	if len(candidates) != 3 || candidates[0].UserID != "far-inactive" {
		t.Fatal("Rank must not mutate its input")
	}
}

func TestWeightedRankerIsDeterministicOnTies(t *testing.T) {
	now := time.Now()
	c := []Candidate{{UserID: "b", LastActiveAt: now, ProfileCreated: now}, {UserID: "a", LastActiveAt: now, ProfileCreated: now}}
	ranked := DefaultRanker().Rank(c, 10, now)
	if ranked[0].UserID != "a" {
		t.Fatalf("ties must be broken by id, got %s", ranked[0].UserID)
	}
}
