package discovery

import (
	"math"
	"math/rand/v2"
	"sort"
	"time"
)

// Ranker orders eligible candidates. Swap the implementation to change the
// recommendation strategy (collaborative filtering, ML scoring…) without
// touching eligibility rules, which stay enforced in SQL.
type Ranker interface {
	Rank(candidates []Candidate, maxDistanceKm int, now time.Time) []Candidate
}

// ScoreRanker is a transparent weighted score:
//   - recently active people first (decays over ~3 days),
//   - shared interests,
//   - proximity relative to the viewer's maximum distance,
//   - a boost for people who already liked the viewer (faster mutual matches),
//   - a little jitter so the deck is not identical on every refresh.
type ScoreRanker struct {
	Jitter func() float64
}

func NewScoreRanker() ScoreRanker {
	return ScoreRanker{Jitter: func() float64 { return rand.Float64() * 0.4 }}
}

func (r ScoreRanker) Score(c Candidate, maxDistanceKm int, now time.Time) float64 {
	hours := now.Sub(c.LastActiveAt).Hours()
	if hours < 0 {
		hours = 0
	}
	score := 3 * math.Exp(-hours/72)
	score += float64(min(c.SharedInterests, 5))
	if c.DistanceKm != nil && maxDistanceKm > 0 {
		score += 2 * math.Max(0, 1-*c.DistanceKm/float64(maxDistanceKm))
	}
	if c.LikedViewer {
		score += 2.5
	}
	return score
}

func (r ScoreRanker) Rank(candidates []Candidate, maxDistanceKm int, now time.Time) []Candidate {
	type scored struct {
		c Candidate
		s float64
	}
	list := make([]scored, len(candidates))
	for i, c := range candidates {
		s := r.Score(c, maxDistanceKm, now)
		if r.Jitter != nil {
			s += r.Jitter()
		}
		list[i] = scored{c, s}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].s > list[j].s })
	out := make([]Candidate, len(list))
	for i, item := range list {
		out[i] = item.c
	}
	return out
}
