package matching

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	ActionLike = "like"
	ActionPass = "pass"

	DefaultDeckSize = 10
	MaxDeckSize     = 30
)

type Match struct {
	ID             string
	ConversationID string
	OtherUserID    string
	CreatedAt      time.Time
}

type SwipeResult struct {
	Matched bool
	Match   *Match
	Card    *profiles.Card
}

type SwipeRequest struct {
	TargetUserID string `json:"targetUserId" binding:"required"`
	Action       string `json:"action" binding:"required"`
}

type DiscoverResponse struct {
	Profiles []profiles.CardResponse `json:"profiles"`
	// Reason explains an empty deck so the client can guide the member.
	Reason string `json:"reason,omitempty"`
}

type MatchResponse struct {
	ID             string                 `json:"id"`
	ConversationID string                 `json:"conversationId"`
	CreatedAt      time.Time              `json:"createdAt"`
	Profile        *profiles.CardResponse `json:"profile,omitempty"`
}

type SwipeResponse struct {
	Matched bool           `json:"matched"`
	Match   *MatchResponse `json:"match,omitempty"`
}
