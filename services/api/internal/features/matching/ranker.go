package matching

import (
	"math"
	"sort"
	"time"
)

// Ranker orders discovery candidates. The default implementation is a simple,
// explainable weighted score; it can be replaced (e.g. by a learned model or
// collaborative filtering) without touching the repository or handlers.
type Ranker interface {
	Rank(now time.Time, maxDistanceKm int, candidates []Candidate) []Candidate
}

type WeightedRanker struct {
	SharedInterestWeight float64
	RecencyWeight        float64
	ProximityWeight      float64
	LikedViewerWeight    float64
	// RecencyHalfLife controls how fast inactive profiles sink.
	RecencyHalfLife time.Duration
}

func DefaultRanker() WeightedRanker {
	return WeightedRanker{
		SharedInterestWeight: 2.0,
		RecencyWeight:        1.5,
		ProximityWeight:      1.0,
		LikedViewerWeight:    0.75,
		RecencyHalfLife:      72 * time.Hour,
	}
}

func (w WeightedRanker) Score(now time.Time, maxDistanceKm int, c Candidate) float64 {
	shared := math.Min(float64(c.SharedInterests), 5) / 5
	hours := math.Max(0, now.Sub(c.LastActiveAt).Hours())
	recency := math.Pow(0.5, hours/w.RecencyHalfLife.Hours())
	proximity := 1.0
	if maxDistanceKm > 0 {
		proximity = 1 - math.Min(c.DistanceKm/float64(maxDistanceKm), 1)
	}
	liked := 0.0
	if c.LikedViewer {
		liked = 1
	}
	return w.SharedInterestWeight*shared + w.RecencyWeight*recency + w.ProximityWeight*proximity + w.LikedViewerWeight*liked
}

func (w WeightedRanker) Rank(now time.Time, maxDistanceKm int, candidates []Candidate) []Candidate {
	type scored struct {
		c     Candidate
		score float64
	}
	items := make([]scored, len(candidates))
	for i, c := range candidates {
		items[i] = scored{c: c, score: w.Score(now, maxDistanceKm, c)}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].score != items[j].score {
			return items[i].score > items[j].score
		}
		return items[i].c.UserID < items[j].c.UserID
	})
	out := make([]Candidate, len(items))
	for i, it := range items {
		out[i] = it.c
	}
	return out
}
