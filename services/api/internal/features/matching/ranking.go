package matching

import (
	"math"
	"sort"
	"time"
)

// Ranker orders discovery candidates. It is an interface so the heuristic
// can later be replaced (collaborative filtering, ML model...) without
// touching the repository or HTTP layers.
type Ranker interface {
	Rank(candidates []Candidate, now time.Time) []Candidate
}

// HeuristicRanker scores candidates with transparent, explainable signals:
// shared interests, proximity, recent activity, and a mild boost for people
// who already liked the viewer (shortens the path to a mutual match without
// revealing who liked whom).
type HeuristicRanker struct{}

func (HeuristicRanker) Score(c Candidate, now time.Time) float64 {
	score := 0.0
	score += math.Min(float64(c.SharedInterests), 5) * 2.0

	if c.DistanceKm != nil {
		// 3 points when very close, decaying with distance.
		score += 3.0 / (1.0 + *c.DistanceKm/10.0)
	}

	inactiveDays := now.Sub(c.LastActiveAt).Hours() / 24
	switch {
	case inactiveDays < 1:
		score += 3
	case inactiveDays < 7:
		score += 2
	case inactiveDays < 30:
		score += 1
	}

	if c.LikedViewer {
		score += 2.5
	}
	return score
}

func (r HeuristicRanker) Rank(candidates []Candidate, now time.Time) []Candidate {
	out := append([]Candidate(nil), candidates...)
	sort.SliceStable(out, func(i, j int) bool {
		si, sj := r.Score(out[i], now), r.Score(out[j], now)
		if si != sj {
			return si > sj
		}
		return out[i].UserID < out[j].UserID
	})
	return out
}
