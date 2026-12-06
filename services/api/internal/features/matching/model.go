package matching

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	DirectionLike = "like"
	DirectionPass = "pass"

	defaultDeckSize = 10
	maxDeckSize     = 30
	candidatePool   = 200
)

// Seeker is the viewer's discovery criteria, loaded from their profile.
type Seeker struct {
	UserID        string
	Gender        string
	BirthDate     time.Time
	InterestedIn  []string
	AgeMin        int
	AgeMax        int
	MaxDistanceKm int
	Latitude      *float64
	Longitude     *float64
	HasPhoto      bool
}

// Candidate carries the signals used by the Ranker.
type Candidate struct {
	UserID          string
	LikedMe         bool
	SharedInterests int
	DistanceKm      *float64
	LastActiveAt    time.Time
}

type SwipeResult struct {
	Matched        bool
	MatchID        string
	ConversationID string
}

type SwipeResponse struct {
	Matched bool           `json:"matched"`
	Match   *MatchResponse `json:"match,omitempty"`
}

type MatchResponse struct {
	ID             string        `json:"id"`
	ConversationID string        `json:"conversationId"`
	CreatedAt      time.Time     `json:"createdAt"`
	Profile        profiles.Card `json:"profile"`
}

type DeckResponse struct {
	Profiles []profiles.Card `json:"profiles"`
}
