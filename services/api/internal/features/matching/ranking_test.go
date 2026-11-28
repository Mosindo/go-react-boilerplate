package matching

import (
	"testing"
	"time"
)

func TestHeuristicRankerOrdersBySignals(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	viewer := Viewer{MaxDistanceKm: 50}
	candidates := []Candidate{
		{UserID: "inactive-far", DistanceKm: 45, LastActiveAt: now.Add(-60 * 24 * time.Hour)},
		{UserID: "close-active-shared", DistanceKm: 2, LastActiveAt: now.Add(-time.Hour), SharedInterests: 4},
		{UserID: "close-active", DistanceKm: 2, LastActiveAt: now.Add(-time.Hour)},
		{UserID: "liked-me", DistanceKm: 2, LastActiveAt: now.Add(-time.Hour), LikedViewer: true},
	}
	ranked := HeuristicRanker{}.Rank(viewer, candidates, now)
	order := []string{ranked[0].UserID, ranked[1].UserID, ranked[2].UserID, ranked[3].UserID}
	want := []string{"close-active-shared", "liked-me", "close-active", "inactive-far"}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("rank order = %v, want %v", order, want)
		}
	}
	for _, c := range ranked {
		if c.Score < 0 || c.Score > 1 {
			t.Fatalf("score out of bounds: %+v", c)
		}
	}
	if candidates[0].Score != 0 {
		t.Fatal("ranker must not mutate its input")
	}
}

func TestHeuristicRankerIsDeterministic(t *testing.T) {
	now := time.Now()
	c := []Candidate{{UserID: "b", LastActiveAt: now}, {UserID: "a", LastActiveAt: now}}
	ranked := HeuristicRanker{}.Rank(Viewer{MaxDistanceKm: 10}, c, now)
	if ranked[0].UserID != "a" {
		t.Fatalf("ties must be broken by id, got %v", ranked)
	}
}

func TestOrderedPair(t *testing.T) {
	a, b := orderedPair("b", "a")
	if a != "a" || b != "b" {
		t.Fatalf("got %s %s", a, b)
	}
}

func TestAgeBoundsOnLeapDay(t *testing.T) {
	now := time.Date(2028, 2, 29, 12, 0, 0, 0, time.UTC)
	after, notAfter := birthdateBounds(18, 30, now)
	if !notAfter.Equal(time.Date(2010, 2, 28, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("someone born 2010-02-28 is 18 on 2028-02-29, bound=%v", notAfter)
	}
	if !after.Equal(time.Date(1997, 2, 28, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected lower bound %v", after)
	}
}

func TestAgeBounds(t *testing.T) {
	now := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	after, notAfter := birthdateBounds(25, 30, now)
	// Born 1996-06-15 is exactly 30 -> allowed; born 1995-06-15 is 31 -> excluded.
	if !after.Before(time.Date(1995, 6, 16, 0, 0, 0, 0, time.UTC)) || !after.Equal(time.Date(1995, 6, 15, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected lower bound %v", after)
	}
	if !notAfter.Equal(time.Date(2001, 6, 15, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected upper bound %v", notAfter)
	}
}
