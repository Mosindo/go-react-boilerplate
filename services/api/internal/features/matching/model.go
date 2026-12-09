package matching

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	ActionLike = "like"
	ActionPass = "pass"
)

// Candidate is a discovery row plus the signals used for ranking. Signals
// such as LikedMe are never exposed to the client.
type Candidate struct {
	Card            profiles.Card
	SharedInterests int
	LikedMe         bool
	LastActiveAt    time.Time
	MaxDistanceKm   int
}

type DiscoveryResponse struct {
	Profiles []profiles.PublicProfile `json:"profiles"`
}

type MatchInfo struct {
	MatchID        string                 `json:"matchId"`
	ConversationID string                 `json:"conversationId"`
	Profile        profiles.PublicProfile `json:"profile"`
	CreatedAt      time.Time              `json:"createdAt"`
}

type SwipeResponse struct {
	Matched bool       `json:"matched"`
	Match   *MatchInfo `json:"match,omitempty"`
}

type SwipeOutcome struct {
	Matched        bool
	MatchID        string
	ConversationID string
	CreatedAt      time.Time
}
