package discovery

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	DefaultBatch = 10
	MaxBatch     = 20
	// poolFactor controls how many filtered candidates are fetched before
	// ranking. Larger pools give the ranker more choice at a higher cost.
	poolFactor = 4
	maxPool    = 80
)

// Candidate is a filtered profile with the signals used for ranking.
type Candidate struct {
	UserID          string
	DistanceKm      float64
	MaxDistanceKm   float64
	LastActiveAt    time.Time
	CreatedAt       time.Time
	LikedViewer     bool
	SharedInterests int
}

type Response struct {
	Profiles []profiles.PublicProfile `json:"profiles"`
}
