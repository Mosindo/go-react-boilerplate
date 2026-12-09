package matching

import (
	"testing"
	"time"

	"example.com/api/internal/features/profiles"
)

func cand(id string, shared int, idle time.Duration, dist *float64, likedMe bool, now time.Time) Candidate {
	return Candidate{
		Card:            profiles.Card{UserID: id, DistanceKm: dist},
		SharedInterests: shared,
		LikedMe:         likedMe,
		LastActiveAt:    now.Add(-idle),
		MaxDistanceKm:   50,
	}
}

func TestSignalRankerOrdersBySignals(t *testing.T) {
	now := time.Now()
	near, far := 2.0, 45.0
	list := []Candidate{
		cand("inactive-far", 0, 60*24*time.Hour, &far, false, now),
		cand("shared-near", 4, time.Hour, &near, false, now),
		cand("liked-me", 0, time.Hour, &far, true, now),
		cand("active-near", 0, time.Hour, &near, false, now),
	}
	ranked := SignalRanker{}.Rank(list, now)
	// A prior like is only a light boost: closeness and activity still win.
	want := []string{"shared-near", "active-near", "liked-me", "inactive-far"}
	for i, id := range want {
		if ranked[i].Card.UserID != id {
			t.Fatalf("position %d: got %s, want %s (full: %v)", i, ranked[i].Card.UserID, id, ids(ranked))
		}
	}
	if list[0].Card.UserID != "inactive-far" {
		t.Fatal("Rank must not mutate its input")
	}
}

func TestSignalRankerLikeIsATieBreaker(t *testing.T) {
	now := time.Now()
	d := 10.0
	ranked := SignalRanker{}.Rank([]Candidate{cand("a", 1, 0, &d, false, now), cand("b", 1, 0, &d, true, now)}, now)
	if ranked[0].Card.UserID != "b" {
		t.Fatal("with equal signals, mutual interest should come first")
	}
}

func TestSignalRankerIsDeterministic(t *testing.T) {
	now := time.Now()
	list := []Candidate{cand("b", 1, 0, nil, false, now), cand("a", 1, 0, nil, false, now)}
	ranked := SignalRanker{}.Rank(list, now)
	if ranked[0].Card.UserID != "a" {
		t.Fatal("ties must be broken by id")
	}
}

func ids(list []Candidate) []string {
	out := make([]string, len(list))
	for i, c := range list {
		out[i] = c.Card.UserID
	}
	return out
}
