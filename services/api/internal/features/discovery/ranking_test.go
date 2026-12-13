package discovery

import (
	"testing"
	"time"

	"example.com/api/internal/features/profiles"
)

func cand(id string, shared int, idle time.Duration, dist *float64) Candidate {
	s := make([]string, shared)
	for i := range s {
		s[i] = "x"
	}
	return Candidate{
		Profile:      profiles.PublicProfile{UserID: id, SharedInterests: s},
		LastActiveAt: time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC).Add(-idle),
		DistanceKm:   dist,
		MaxDistance:  50,
	}
}

func TestDefaultRankerPrefersSharedInterestsActivityAndProximity(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	near, far := 2.0, 45.0
	ranked := DefaultRanker{}.Rank([]Candidate{
		cand("inactive", 0, 30*24*time.Hour, nil),
		cand("shared", 3, 48*time.Hour, nil),
		cand("active-near", 0, 0, &near),
		cand("active-far", 0, 0, &far),
	}, now)
	order := []string{}
	for _, c := range ranked {
		order = append(order, c.Profile.UserID)
	}
	want := []string{"shared", "active-near", "active-far", "inactive"}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("unexpected order %v, want %v", order, want)
		}
	}
}

func TestScoreCapsSharedInterests(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	if Score(cand("a", 5, 0, nil), now) != Score(cand("b", 9, 0, nil), now) {
		t.Fatal("shared interests must be capped at 5")
	}
}

func TestOrderedPair(t *testing.T) {
	a, b := orderedPair("b-id", "a-id")
	if a != "a-id" || b != "b-id" {
		t.Fatalf("pair not ordered: %s %s", a, b)
	}
	a2, b2 := orderedPair("a-id", "b-id")
	if a2 != a || b2 != b {
		t.Fatal("pair ordering must be symmetric")
	}
}
