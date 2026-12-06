package matching

import (
	"testing"
	"time"
)

func TestDefaultRankerPrefersMutualInterestAndActivity(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	near, far := 2.0, 300.0
	candidates := []Candidate{
		{UserID: "stale-far", DistanceKm: &far, LastActiveAt: now.AddDate(0, -3, 0)},
		{UserID: "active-near", DistanceKm: &near, LastActiveAt: now.Add(-time.Hour), SharedInterests: 2},
		{UserID: "liked-me", LikedMe: true, LastActiveAt: now.AddDate(0, 0, -10)},
	}
	ranked := DefaultRanker{}.Rank(candidates, now)
	if ranked[0].UserID != "active-near" || ranked[2].UserID != "stale-far" {
		t.Fatalf("unexpected order: %v, %v, %v", ranked[0].UserID, ranked[1].UserID, ranked[2].UserID)
	}
	if Score(candidates[2], now) <= Score(Candidate{LastActiveAt: now.AddDate(0, 0, -10)}, now) {
		t.Fatal("a like received must raise the score")
	}
}

func TestBirthBounds(t *testing.T) {
	now := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	earliest, latest := birthBounds(now, 25, 30)
	if !latest.Equal(time.Date(2001, 6, 15, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("latest birth date for age 25: %v", latest)
	}
	if !earliest.Equal(time.Date(1995, 6, 16, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("earliest birth date for age 30: %v", earliest)
	}
}
