package matching

import (
	"math"
	"sort"
	"time"
)

// Ranker orders discovery candidates. It is an interface so the
// recommendation algorithm can evolve (collaborative filtering, ML scoring…)
// without touching the HTTP or SQL layers.
type Ranker interface {
	Rank(candidates []Candidate, now time.Time, limit int) []Candidate
}

// SignalRanker is a transparent, explainable scoring function:
//   - people who already liked you surface first (it makes matches happen),
//   - shared interests,
//   - recent activity (no point showing dormant accounts),
//   - proximity.
//
// There is no paid boost: every member is ranked by the same rules.
type SignalRanker struct{}

const (
	weightLikedMe      = 2.0
	weightPerInterest  = 0.4
	maxScoredInterests = 5
	weightActivity     = 1.5
	activityHalfLifeH  = 72.0
	weightDistance     = 1.0
	distanceHorizonKm  = 100.0
	unknownDistanceVal = 0.3
)

func Score(c Candidate, now time.Time) float64 {
	score := 0.0
	if c.LikedMe {
		score += weightLikedMe
	}
	shared := c.SharedInterests
	if shared > maxScoredInterests {
		shared = maxScoredInterests
	}
	score += float64(shared) * weightPerInterest

	hours := now.Sub(c.LastActiveAt).Hours()
	if hours < 0 {
		hours = 0
	}
	score += weightActivity * math.Exp(-hours/activityHalfLifeH)

	if c.DistanceKm != nil {
		d := math.Min(*c.DistanceKm, distanceHorizonKm)
		score += weightDistance * (1 - d/distanceHorizonKm)
	} else {
		score += weightDistance * unknownDistanceVal
	}
	return score
}

func (SignalRanker) Rank(candidates []Candidate, now time.Time, limit int) []Candidate {
	type scored struct {
		c Candidate
		s float64
	}
	items := make([]scored, len(candidates))
	for i, c := range candidates {
		items[i] = scored{c: c, s: Score(c, now)}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].s != items[j].s {
			return items[i].s > items[j].s
		}
		return items[i].c.UserID < items[j].c.UserID
	})
	if limit > len(items) {
		limit = len(items)
	}
	out := make([]Candidate, limit)
	for i := 0; i < limit; i++ {
		out[i] = items[i].c
	}
	return out
}
