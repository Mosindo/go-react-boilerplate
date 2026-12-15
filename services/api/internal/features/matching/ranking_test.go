package matching

import (
	"testing"
	"time"
)

func ptr(v float64) *float64 { return &v }

func TestRankPrefersLikesInterestsActivityAndProximity(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	base := Candidate{LastActiveAt: now.Add(-time.Hour), DistanceKm: ptr(10)}

	likedMe := base
	likedMe.UserID = "liked"
	likedMe.LikedMe = true

	interests := base
	interests.UserID = "interests"
	interests.SharedInterests = 4

	dormant := base
	dormant.UserID = "dormant"
	dormant.LastActiveAt = now.Add(-60 * 24 * time.Hour)

	far := base
	far.UserID = "far"
	far.DistanceKm = ptr(95)

	plain := base
	plain.UserID = "plain"

	ranked := SignalRanker{}.Rank([]Candidate{dormant, far, plain, interests, likedMe}, now, 10)
	order := make([]string, len(ranked))
	for i, c := range ranked {
		order[i] = c.UserID
	}
	want := []string{"liked", "interests", "plain", "far", "dormant"}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("unexpected order %v, want %v", order, want)
		}
	}
}

func TestRankRespectsLimitAndIsDeterministic(t *testing.T) {
	now := time.Now()
	cands := []Candidate{{UserID: "b", LastActiveAt: now}, {UserID: "a", LastActiveAt: now}, {UserID: "c", LastActiveAt: now}}
	ranked := SignalRanker{}.Rank(cands, now, 2)
	if len(ranked) != 2 || ranked[0].UserID != "a" || ranked[1].UserID != "b" {
		t.Fatalf("unexpected ranking %+v", ranked)
	}
}

func TestScoreCapsSharedInterests(t *testing.T) {
	now := time.Now()
	a := Score(Candidate{SharedInterests: 5, LastActiveAt: now}, now)
	b := Score(Candidate{SharedInterests: 50, LastActiveAt: now}, now)
	if a != b {
		t.Fatalf("expected capped interest score, got %v vs %v", a, b)
	}
}
