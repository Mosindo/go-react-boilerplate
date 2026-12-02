package discovery

import (
	"testing"
	"time"
)

func TestDefaultRankerOrdersBySignals(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	near, far := 2.0, 45.0
	candidates := []Candidate{
		{UserID: "inactive", LastActiveAt: now.Add(-30 * 24 * time.Hour), DistanceKm: &near},
		{UserID: "far", LastActiveAt: now.Add(-time.Hour), DistanceKm: &far},
		{UserID: "near", LastActiveAt: now.Add(-time.Hour), DistanceKm: &near},
		{UserID: "near-shared", LastActiveAt: now.Add(-time.Hour), DistanceKm: &near, SharedInterests: 4},
	}
	got := DefaultRanker{}.Rank(now, 50, candidates)
	want := []string{"near-shared", "near", "far", "inactive"}
	for i, id := range want {
		if got[i].UserID != id {
			t.Fatalf("position %d: got %s, want %s (full: %+v)", i, got[i].UserID, id, got)
		}
	}
}

func TestScoreIsDeterministicForTies(t *testing.T) {
	now := time.Now()
	a := Candidate{UserID: "a", LastActiveAt: now}
	b := Candidate{UserID: "b", LastActiveAt: now}
	got := DefaultRanker{}.Rank(now, 10, []Candidate{b, a})
	if got[0].UserID != "a" {
		t.Fatalf("ties must be broken by user id")
	}
	if Score(now, 10, Candidate{LastActiveAt: now, LikedMe: true}) <= Score(now, 10, Candidate{LastActiveAt: now}) {
		t.Fatalf("a reciprocal like should raise the score")
	}
}
