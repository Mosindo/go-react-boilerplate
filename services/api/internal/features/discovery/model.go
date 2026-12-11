package discovery

import (
	"time"

	"example.com/api/internal/features/profiles"
)

// Viewer is the member asking for recommendations.
type Viewer struct {
	UserID        string
	Gender        string
	Birthdate     time.Time
	Latitude      *float64
	Longitude     *float64
	InterestedIn  []string
	MinAge        int
	MaxAge        int
	MaxDistanceKm int
	PhotoCount    int
}

// Candidate is an eligible profile with the signals used for ranking.
type Candidate struct {
	UserID          string
	DistanceKm      float64
	SharedInterests int
	LastActiveAt    time.Time
	ProfileCreated  time.Time
	BioLength       int
	PhotoCount      int
}

type FeedResponse struct {
	Profiles []profiles.PublicProfileResponse `json:"profiles"`
}
