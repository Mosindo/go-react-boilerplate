package discovery

import (
	"math"
	"sort"
	"time"
)

// Ranker orders discovery candidates. It is an interface so the
// recommendation strategy can evolve (collaborative filtering, ML scoring,
// diversity rules...) without touching the handler or repository.
type Ranker interface {
	Rank(candidates []Candidate, now time.Time) []Candidate
}

// DefaultRanker blends three transparent signals:
//   - shared interests (strongest signal, capped),
//   - recent activity (people likely to answer),
//   - proximity (closer is better, when both shared a location).
type DefaultRanker struct{}

func (DefaultRanker) Rank(candidates []Candidate, now time.Time) []Candidate {
	type scored struct {
		c     Candidate
		score float64
	}
	items := make([]scored, len(candidates))
	for i, c := range candidates {
		items[i] = scored{c: c, score: Score(c, now)}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].score == items[j].score {
			return items[i].c.Profile.UserID < items[j].c.Profile.UserID
		}
		return items[i].score > items[j].score
	})
	out := make([]Candidate, len(items))
	for i, it := range items {
		out[i] = it.c
	}
	return out
}

// Score returns the ranking score of a single candidate.
func Score(c Candidate, now time.Time) float64 {
	shared := math.Min(float64(len(c.Profile.SharedInterests)), 5)
	score := 3 * shared

	hoursIdle := math.Max(0, now.Sub(c.LastActiveAt).Hours())
	score += 5 / (1 + hoursIdle/24)

	if c.DistanceKm != nil && c.MaxDistance > 0 {
		score += 2 * math.Max(0, 1-*c.DistanceKm/float64(c.MaxDistance))
	}
	return score
}
