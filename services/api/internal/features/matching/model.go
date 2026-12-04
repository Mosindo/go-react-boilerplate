package matching

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	ActionLike = "like"
	ActionPass = "pass"
)

// Candidate is a discovery candidate with the signals used for ranking.
type Candidate struct {
	UserID          string
	DistanceKm      float64
	MaxDistanceKm   int
	LastActiveAt    time.Time
	LikedViewer     bool
	SharedInterests int
}

type Match struct {
	ID             string
	ConversationID string
	UserLowID      string
	UserHighID     string
	CreatedAt      time.Time
}

func (m Match) PeerOf(userID string) string {
	if m.UserLowID == userID {
		return m.UserHighID
	}
	return m.UserLowID
}

type SwipeRequest struct {
	TargetUserID string `json:"targetUserId" binding:"required,uuid"`
	Action       string `json:"action" binding:"required,oneof=like pass"`
}

type DiscoveryResponse struct {
	Profiles []profiles.PublicProfile `json:"profiles"`
}

type MatchResponse struct {
	ID             string                 `json:"id"`
	ConversationID string                 `json:"conversationId"`
	CreatedAt      time.Time              `json:"createdAt"`
	Profile        profiles.PublicProfile `json:"profile"`
}

type SwipeResponse struct {
	Matched bool           `json:"matched"`
	Match   *MatchResponse `json:"match,omitempty"`
}
