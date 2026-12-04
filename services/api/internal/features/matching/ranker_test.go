package matching

import (
	"testing"
	"time"
)

func TestScoreRankerOrdering(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	candidates := []Candidate{
		{UserID: "far-inactive", DistanceKm: 45, MaxDistanceKm: 50, LastActiveAt: now.Add(-30 * 24 * time.Hour)},
		{UserID: "near-active", DistanceKm: 2, MaxDistanceKm: 50, LastActiveAt: now.Add(-time.Hour)},
		{UserID: "liked-me", DistanceKm: 30, MaxDistanceKm: 50, LastActiveAt: now.Add(-48 * time.Hour), LikedViewer: true},
		{UserID: "shared", DistanceKm: 45, MaxDistanceKm: 50, LastActiveAt: now.Add(-30 * 24 * time.Hour), SharedInterests: 4},
	}
	ranked := ScoreRanker{}.Rank(candidates, now)
	want := []string{"liked-me", "near-active", "shared", "far-inactive"}
	for i, id := range want {
		if ranked[i].UserID != id {
			t.Fatalf("position %d: got %s, want %s (full: %+v)", i, ranked[i].UserID, id, ranked)
		}
	}
	if candidates[0].UserID != "far-inactive" {
		t.Fatal("Rank must not mutate its input")
	}
}

func TestScoreRankerIsDeterministicOnTies(t *testing.T) {
	now := time.Now()
	c := []Candidate{{UserID: "b", LastActiveAt: now}, {UserID: "a", LastActiveAt: now}}
	ranked := ScoreRanker{}.Rank(c, now)
	if ranked[0].UserID != "a" {
		t.Fatal("ties must be broken by user id")
	}
}

func TestMatchPeerOf(t *testing.T) {
	m := Match{UserLowID: "a", UserHighID: "b"}
	if m.PeerOf("a") != "b" || m.PeerOf("b") != "a" {
		t.Fatal("PeerOf mismatch")
	}
}
