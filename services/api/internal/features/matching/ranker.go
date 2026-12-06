package matching

import (
	"math"
	"sort"
	"time"
)

// Ranker orders a candidate pool. It is the extension point for a better
// recommendation algorithm (collaborative filtering, ML scoring...): the SQL
// layer only guarantees hard constraints (preferences, blocks, history).
type Ranker interface {
	Rank(candidates []Candidate, now time.Time) []Candidate
}

// DefaultRanker is a transparent weighted score: mutual interest first, then
// shared interests, proximity and recent activity.
type DefaultRanker struct{}

func (DefaultRanker) Rank(candidates []Candidate, now time.Time) []Candidate {
	scored := make([]struct {
		c     Candidate
		score float64
	}, len(candidates))
	for i, c := range candidates {
		scored[i].c = c
		scored[i].score = Score(c, now)
	}
	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].score == scored[j].score {
			return scored[i].c.UserID < scored[j].c.UserID
		}
		return scored[i].score > scored[j].score
	})
	out := make([]Candidate, len(scored))
	for i, s := range scored {
		out[i] = s.c
	}
	return out
}

// Score returns a value in roughly [0, 10].
func Score(c Candidate, now time.Time) float64 {
	score := 0.0
	if c.LikedMe {
		score += 3
	}
	score += math.Min(float64(c.SharedInterests), 5) * 0.6
	if c.DistanceKm != nil {
		// 2 points when very close, fading to 0 around 100 km.
		score += 2 * math.Max(0, 1-*c.DistanceKm/100)
	}
	idleDays := now.Sub(c.LastActiveAt).Hours() / 24
	score += 2 * math.Max(0, 1-idleDays/30)
	return score
}
