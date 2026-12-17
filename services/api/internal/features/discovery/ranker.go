package discovery

import (
	"math"
	"sort"
	"time"
)

// Ranker orders candidates. Swap the implementation (collaborative
// filtering, ML model, ...) without touching filtering or the API.
type Ranker interface {
	Rank(candidates []Candidate, now time.Time) []Candidate
}

// HeuristicRanker is a transparent, explainable scoring function:
//
//	score = 3.0 * likedViewer          (reciprocity: likely match)
//	      + 2.0 * min(shared, 5) / 5   (common interests)
//	      + 2.0 * exp(-inactiveDays/7) (recently active members)
//	      + 1.5 * (1 - distance/max)   (proximity)
//	      + 0.5 * newcomer(< 7 days)   (help new members get seen)
type HeuristicRanker struct{}

func (HeuristicRanker) Score(c Candidate, now time.Time) float64 {
	score := 0.0
	if c.LikedViewer {
		score += 3.0
	}
	shared := math.Min(float64(c.SharedInterests), 5)
	score += 2.0 * shared / 5
	inactiveDays := now.Sub(c.LastActiveAt).Hours() / 24
	if inactiveDays < 0 {
		inactiveDays = 0
	}
	score += 2.0 * math.Exp(-inactiveDays/7)
	if c.MaxDistanceKm > 0 {
		score += 1.5 * math.Max(0, 1-c.DistanceKm/c.MaxDistanceKm)
	}
	if now.Sub(c.CreatedAt) < 7*24*time.Hour {
		score += 0.5
	}
	return score
}

func (r HeuristicRanker) Rank(candidates []Candidate, now time.Time) []Candidate {
	out := append([]Candidate(nil), candidates...)
	scores := make(map[string]float64, len(out))
	for _, c := range out {
		scores[c.UserID] = r.Score(c, now)
	}
	sort.SliceStable(out, func(i, j int) bool {
		si, sj := scores[out[i].UserID], scores[out[j].UserID]
		if si != sj {
			return si > sj
		}
		return out[i].UserID < out[j].UserID
	})
	return out
}
