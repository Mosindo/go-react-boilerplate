package matching

import (
	"math"
	"sort"
	"time"
)

// Ranker orders eligible candidates. Hard constraints (preferences, blocks,
// already swiped...) are enforced in SQL; a Ranker only decides the order,
// so the recommendation strategy can evolve without touching safety rules.
type Ranker interface {
	Rank(viewer Viewer, candidates []Candidate, now time.Time) []Candidate
}

// HeuristicRanker blends shared interests, proximity, recent activity and
// reciprocal interest. Weights sum to 1 so scores stay within [0, 1].
type HeuristicRanker struct{}

const (
	weightInterests = 0.35
	weightProximity = 0.25
	weightActivity  = 0.25
	weightReciprock = 0.15
)

func (HeuristicRanker) Rank(viewer Viewer, candidates []Candidate, now time.Time) []Candidate {
	out := make([]Candidate, len(candidates))
	copy(out, candidates)
	maxDist := float64(viewer.MaxDistanceKm)
	if maxDist <= 0 {
		maxDist = 1
	}
	for i := range out {
		c := &out[i]
		interests := math.Min(float64(c.SharedInterests), 5) / 5
		proximity := 1 - math.Min(c.DistanceKm/maxDist, 1)
		activity := activityScore(now.Sub(c.LastActiveAt))
		reciprocal := 0.0
		if c.LikedViewer {
			reciprocal = 1
		}
		c.Score = weightInterests*interests + weightProximity*proximity + weightActivity*activity + weightReciprock*reciprocal
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].UserID < out[j].UserID
	})
	return out
}

func activityScore(idle time.Duration) float64 {
	switch {
	case idle <= 24*time.Hour:
		return 1
	case idle <= 7*24*time.Hour:
		return 0.6
	case idle <= 30*24*time.Hour:
		return 0.3
	default:
		return 0
	}
}
