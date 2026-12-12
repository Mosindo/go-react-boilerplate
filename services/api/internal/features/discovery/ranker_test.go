package discovery

import (
	"testing"
	"time"
)

func TestScoreRankerOrdersBySignals(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	near, far := 2.0, 45.0
	candidates := []Candidate{
		{UserID: "inactive", LastActiveAt: now.Add(-30 * 24 * time.Hour)},
		{UserID: "far", LastActiveAt: now, DistanceKm: &far},
		{UserID: "near-shared", LastActiveAt: now, DistanceKm: &near, SharedInterests: 3},
		{UserID: "liked-me", LastActiveAt: now.Add(-time.Hour), LikedViewer: true, SharedInterests: 3, DistanceKm: &near},
	}
	ranked := ScoreRanker{}.Rank(candidates, 50, now)
	want := []string{"liked-me", "near-shared", "far", "inactive"}
	for i, id := range want {
		if ranked[i].UserID != id {
			t.Fatalf("position %d: got %s, want %s (full: %+v)", i, ranked[i].UserID, id, ranked)
		}
	}
}

func TestScoreCapsSharedInterests(t *testing.T) {
	now := time.Now()
	r := ScoreRanker{}
	a := r.Score(Candidate{LastActiveAt: now, SharedInterests: 5}, 50, now)
	b := r.Score(Candidate{LastActiveAt: now, SharedInterests: 9}, 50, now)
	if a != b {
		t.Fatalf("shared interests should be capped: %v vs %v", a, b)
	}
}
