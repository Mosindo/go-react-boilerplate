package matching

import (
	"math"
	"sort"
	"time"
)

// Ranker orders discovery candidates. The SQL layer guarantees eligibility
// (mutual preferences, distance, blocks, already-seen); the ranker only decides
// the order, so the recommendation algorithm can evolve independently.
type Ranker interface {
	Rank(candidates []Candidate, now time.Time) []Candidate
}

// ScoreRanker is a transparent weighted score:
//   - people who already liked the viewer come first (creates matches faster);
//   - shared interests;
//   - recent activity (decays over ~3 days);
//   - proximity relative to the viewer's maximum distance.
type ScoreRanker struct{}

func (ScoreRanker) Score(c Candidate, now time.Time) float64 {
	score := 0.0
	if c.LikedViewer {
		score += 3
	}
	score += 0.5 * math.Min(float64(c.SharedInterests), 5)
	hours := now.Sub(c.LastActiveAt).Hours()
	if hours < 0 {
		hours = 0
	}
	score += 2 * math.Exp(-hours/72)
	if c.MaxDistanceKm > 0 {
		score += 1.5 * math.Max(0, 1-c.DistanceKm/float64(c.MaxDistanceKm))
	}
	return score
}

func (r ScoreRanker) Rank(candidates []Candidate, now time.Time) []Candidate {
	ranked := append([]Candidate(nil), candidates...)
	sort.SliceStable(ranked, func(i, j int) bool {
		si, sj := r.Score(ranked[i], now), r.Score(ranked[j], now)
		if si != sj {
			return si > sj
		}
		return ranked[i].UserID < ranked[j].UserID
	})
	return ranked
}
