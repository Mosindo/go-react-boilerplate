package discovery

import (
	"time"

	"example.com/api/internal/features/profiles"
)

// Candidate is a profile that passed every hard filter, with the signals used for ranking.
type Candidate struct {
	UserID          string
	LastActiveAt    time.Time
	DistanceKm      *float64
	SharedInterests int
	LikedMe         bool
}

type FeedResponse struct {
	Profiles []profiles.PublicProfile `json:"profiles"`
}
