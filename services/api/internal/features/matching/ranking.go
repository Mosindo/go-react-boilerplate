package matching

import (
	"math"
	"sort"
	"time"
)

// Ranker orders discovery candidates. It is an interface so the scoring can
// evolve (learning-to-rank, collaborative filtering, ...) without touching
// the SQL eligibility rules, which stay the single source of truth for who
// may be shown.
type Ranker interface {
	Rank(candidates []Candidate, now time.Time) []Candidate
}

// SignalRanker is the default transparent heuristic:
//   - shared interests (up to 5) weigh the most,
//   - recently active members come first,
//   - closer members score higher relative to the requester's radius,
//   - members who already liked the requester get a boost so mutual interest
//     surfaces quickly (the like itself is never revealed).
type SignalRanker struct{}

func (SignalRanker) Score(c Candidate, now time.Time) float64 {
	score := 0.0
	score += 2.0 * math.Min(float64(c.SharedInterests), 5) / 5

	idleDays := now.Sub(c.LastActiveAt).Hours() / 24
	if idleDays < 0 {
		idleDays = 0
	}
	score += 1.5 * math.Exp(-idleDays/7)

	if c.Card.DistanceKm != nil && c.MaxDistanceKm > 0 {
		score += 1.0 * math.Max(0, 1-*c.Card.DistanceKm/float64(c.MaxDistanceKm))
	} else {
		score += 0.3
	}

	// Small weight: enough to surface mutual interest sooner, too small to
	// be reliably inferred from the order of cards.
	if c.LikedMe {
		score += 0.35
	}
	return score
}

func (r SignalRanker) Rank(candidates []Candidate, now time.Time) []Candidate {
	out := append([]Candidate(nil), candidates...)
	scores := make(map[string]float64, len(out))
	for _, c := range out {
		scores[c.Card.UserID] = r.Score(c, now)
	}
	sort.SliceStable(out, func(i, j int) bool {
		si, sj := scores[out[i].Card.UserID], scores[out[j].Card.UserID]
		if si != sj {
			return si > sj
		}
		return out[i].Card.UserID < out[j].Card.UserID
	})
	return out
}
