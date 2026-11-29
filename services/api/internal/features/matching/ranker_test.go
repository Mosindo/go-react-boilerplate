package matching

import (
	"testing"
	"time"
)

func TestWeightedRankerPrefersCompatibleActiveNearbyProfiles(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	r := DefaultRanker()
	cands := []Candidate{
		{UserID: "far-inactive", DistanceKm: 45, SharedInterests: 0, LastActiveAt: now.Add(-30 * 24 * time.Hour)},
		{UserID: "near-shared", DistanceKm: 2, SharedInterests: 4, LastActiveAt: now.Add(-time.Hour)},
		{UserID: "near-noshared", DistanceKm: 2, SharedInterests: 0, LastActiveAt: now.Add(-time.Hour)},
	}
	ranked := r.Rank(now, 50, cands)
	if ranked[0].UserID != "near-shared" || ranked[2].UserID != "far-inactive" {
		t.Fatalf("unexpected order: %v, %v, %v", ranked[0].UserID, ranked[1].UserID, ranked[2].UserID)
	}
}

func TestWeightedRankerIsDeterministic(t *testing.T) {
	now := time.Now()
	same := Candidate{DistanceKm: 5, LastActiveAt: now}
	a, b := same, same
	a.UserID, b.UserID = "b", "a"
	ranked := DefaultRanker().Rank(now, 50, []Candidate{a, b})
	if ranked[0].UserID != "a" {
		t.Fatal("ties must be broken by user id")
	}
}

func TestPairKeyIsOrderIndependent(t *testing.T) {
	if pairKey("a", "b") != pairKey("b", "a") {
		t.Fatal("pair key must not depend on argument order")
	}
	lo, hi := orderedPair("b", "a")
	if lo != "a" || hi != "b" {
		t.Fatal("orderedPair must sort ids")
	}
}
