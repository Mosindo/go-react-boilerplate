package discovery

import (
	"hash/fnv"
	"math"
	"sort"
	"time"
)

// Candidate holds the signals used to order the discovery feed.
type Candidate struct {
	UserID          string
	LastActiveAt    time.Time
	CreatedAt       time.Time
	LikedViewer     bool
	SharedInterests int
	DistanceKm      *float64
}

// Ranker orders candidates. It is an interface so the recommendation
// algorithm can evolve (collaborative filtering, ML scoring...) without
// touching the query or HTTP layers.
type Ranker interface {
	Rank(viewerID string, maxDistanceKm int, candidates []Candidate, now time.Time) []Candidate
}

// DefaultRanker is a transparent weighted score:
//   - reciprocity: people who already liked the viewer come first, which
//     turns likes into matches faster;
//   - affinity: shared interests;
//   - freshness: recently active members are more likely to answer;
//   - proximity: closer is better within the viewer's radius;
//   - newcomers get a small boost so they are seen;
//   - a small deterministic daily jitter avoids a frozen order.
type DefaultRanker struct{}

func (DefaultRanker) Score(viewerID string, maxDistanceKm int, c Candidate, now time.Time) float64 {
	score := 0.0
	if c.LikedViewer {
		score += 3
	}
	shared := c.SharedInterests
	if shared > 5 {
		shared = 5
	}
	score += 0.6 * float64(shared)

	hours := now.Sub(c.LastActiveAt).Hours()
	if hours < 0 {
		hours = 0
	}
	score += 2 * math.Exp(-hours/72)

	if c.DistanceKm != nil && maxDistanceKm > 0 {
		ratio := *c.DistanceKm / float64(maxDistanceKm)
		if ratio > 1 {
			ratio = 1
		}
		score += 1.5 * (1 - ratio)
	} else {
		score += 0.5
	}

	if now.Sub(c.CreatedAt) < 7*24*time.Hour {
		score += 0.5
	}

	return score + jitter(viewerID, c.UserID, now)
}

func (r DefaultRanker) Rank(viewerID string, maxDistanceKm int, candidates []Candidate, now time.Time) []Candidate {
	type scored struct {
		c     Candidate
		score float64
	}
	list := make([]scored, len(candidates))
	for i, c := range candidates {
		list[i] = scored{c: c, score: r.Score(viewerID, maxDistanceKm, c, now)}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].score > list[j].score })
	out := make([]Candidate, len(list))
	for i, s := range list {
		out[i] = s.c
	}
	return out
}

// jitter returns a value in [0, 0.5) that is stable for a viewer/candidate
// pair during a given day.
func jitter(viewerID, candidateID string, now time.Time) float64 {
	h := fnv.New32a()
	h.Write([]byte(viewerID))
	h.Write([]byte{0})
	h.Write([]byte(candidateID))
	h.Write([]byte(now.UTC().Format("2006-01-02")))
	return float64(h.Sum32()%1000) / 2000
}
