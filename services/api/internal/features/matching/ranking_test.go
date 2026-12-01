package matching

import (
	"testing"
	"time"
)

func f(v float64) *float64 { return &v }

func TestHeuristicRankerOrdersBySignals(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	candidates := []Candidate{
		{UserID: "far-inactive", DistanceKm: f(200), LastActiveAt: now.Add(-60 * 24 * time.Hour)},
		{UserID: "close-active-shared", DistanceKm: f(2), LastActiveAt: now.Add(-time.Hour), SharedInterests: 3},
		{UserID: "close-active", DistanceKm: f(2), LastActiveAt: now.Add(-time.Hour)},
	}
	ranked := HeuristicRanker{}.Rank(candidates, now)
	want := []string{"close-active-shared", "close-active", "far-inactive"}
	for i, id := range want {
		if ranked[i].UserID != id {
			t.Fatalf("position %d: got %s want %s", i, ranked[i].UserID, id)
		}
	}
	if candidates[0].UserID != "far-inactive" {
		t.Fatal("Rank must not mutate its input")
	}
}

func TestHeuristicRankerIsDeterministicOnTies(t *testing.T) {
	now := time.Now()
	c := []Candidate{{UserID: "b", LastActiveAt: now}, {UserID: "a", LastActiveAt: now}}
	ranked := HeuristicRanker{}.Rank(c, now)
	if ranked[0].UserID != "a" {
		t.Fatal("ties must be broken by id for stable pagination")
	}
}

func TestLikeBoostAndInterestCap(t *testing.T) {
	now := time.Now()
	r := HeuristicRanker{}
	base := Candidate{UserID: "x", LastActiveAt: now}
	liked := base
	liked.LikedViewer = true
	if r.Score(liked, now) <= r.Score(base, now) {
		t.Fatal("liked-viewer candidates should be boosted")
	}
	many := base
	many.SharedInterests = 50
	five := base
	five.SharedInterests = 5
	if r.Score(many, now) != r.Score(five, now) {
		t.Fatal("shared interests contribution must be capped")
	}
}
