package discovery

import (
	"math"
	"sort"
	"time"
)

// Ranker orders eligible candidates. Hard constraints (preferences, blocks, already-seen)
// are enforced in SQL; ranking is a separate, swappable step so the recommendation
// algorithm can evolve (or be A/B tested) without touching eligibility rules.
type Ranker interface {
	Rank(now time.Time, maxDistanceKm int, candidates []Candidate) []Candidate
}

// DefaultRanker blends recent activity, proximity, shared interests and reciprocity.
type DefaultRanker struct{}

func (DefaultRanker) Rank(now time.Time, maxDistanceKm int, candidates []Candidate) []Candidate {
	type scored struct {
		c     Candidate
		score float64
	}
	list := make([]scored, 0, len(candidates))
	for _, c := range candidates {
		list = append(list, scored{c: c, score: Score(now, maxDistanceKm, c)})
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].score != list[j].score {
			return list[i].score > list[j].score
		}
		return list[i].c.UserID < list[j].c.UserID
	})
	out := make([]Candidate, len(list))
	for i, s := range list {
		out[i] = s.c
	}
	return out
}

func Score(now time.Time, maxDistanceKm int, c Candidate) float64 {
	hours := now.Sub(c.LastActiveAt).Hours()
	if hours < 0 {
		hours = 0
	}
	activity := math.Exp(-hours / 72) // half-weight after ~2 days of inactivity

	proximity := 0.5 // unknown distance: neutral
	if c.DistanceKm != nil && maxDistanceKm > 0 {
		proximity = math.Max(0, 1-*c.DistanceKm/float64(maxDistanceKm))
	}

	shared := math.Min(float64(c.SharedInterests), 5) / 5

	reciprocity := 0.0
	if c.LikedMe {
		reciprocity = 1
	}

	return 3*activity + 2*proximity + 1.5*shared + 1*reciprocity
}
