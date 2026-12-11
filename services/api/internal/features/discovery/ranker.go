package discovery

import (
	"math"
	"sort"
	"time"
)

// Ranker orders eligible candidates. Eligibility (preferences, distance, blocks, already-seen
// profiles) is enforced in SQL; ranking is pure Go so the algorithm can evolve and be tested
// independently (e.g. swap in collaborative filtering or an ELO-style desirability score).
type Ranker interface {
	Rank(candidates []Candidate, maxDistanceKm int, now time.Time) []Candidate
}

// WeightedRanker scores candidates with a transparent linear model.
type WeightedRanker struct {
	SharedInterestWeight float64
	ProximityWeight      float64
	ActivityWeight       float64
	CompletenessWeight   float64
	NewcomerWeight       float64
}

func DefaultRanker() WeightedRanker {
	return WeightedRanker{
		SharedInterestWeight: 12,
		ProximityWeight:      25,
		ActivityWeight:       30,
		CompletenessWeight:   10,
		NewcomerWeight:       8,
	}
}

func (r WeightedRanker) Score(c Candidate, maxDistanceKm int, now time.Time) float64 {
	score := r.SharedInterestWeight * math.Min(float64(c.SharedInterests), 5)

	if maxDistanceKm > 0 {
		proximity := 1 - math.Min(c.DistanceKm/float64(maxDistanceKm), 1)
		score += r.ProximityWeight * proximity
	}

	// Recently active members are more likely to answer: decays over ~2 weeks.
	idleDays := now.Sub(c.LastActiveAt).Hours() / 24
	if idleDays < 0 {
		idleDays = 0
	}
	score += r.ActivityWeight * math.Exp(-idleDays/14)

	completeness := math.Min(float64(c.PhotoCount), 4)/4*0.6 + math.Min(float64(c.BioLength), 120)/120*0.4
	score += r.CompletenessWeight * completeness

	// Give new profiles a little visibility during their first week.
	if now.Sub(c.ProfileCreated) < 7*24*time.Hour {
		score += r.NewcomerWeight
	}
	return score
}

func (r WeightedRanker) Rank(candidates []Candidate, maxDistanceKm int, now time.Time) []Candidate {
	ranked := make([]Candidate, len(candidates))
	copy(ranked, candidates)
	scores := make(map[string]float64, len(ranked))
	for _, c := range ranked {
		scores[c.UserID] = r.Score(c, maxDistanceKm, now)
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		si, sj := scores[ranked[i].UserID], scores[ranked[j].UserID]
		if si != sj {
			return si > sj
		}
		return ranked[i].UserID < ranked[j].UserID
	})
	return ranked
}
