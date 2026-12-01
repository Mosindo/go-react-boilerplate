package matching

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	ActionLike = "like"
	ActionPass = "pass"
)

// Candidate is a discovery row before ranking.
type Candidate struct {
	UserID          string
	DistanceKm      *float64
	LastActiveAt    time.Time
	SharedInterests int
	LikedViewer     bool
}

type DiscoveryResponse struct {
	Profiles []profiles.Card `json:"profiles"`
}

type SwipeRequest struct {
	TargetUserID string `json:"targetUserId" binding:"required,uuid"`
	Action       string `json:"action" binding:"required,oneof=like pass"`
}

type MatchSummary struct {
	ID             string        `json:"id"`
	ConversationID string        `json:"conversationId"`
	CreatedAt      time.Time     `json:"createdAt"`
	User           profiles.Card `json:"user"`
	LastMessage    *LastMessage  `json:"lastMessage,omitempty"`
	UnreadCount    int           `json:"unreadCount"`
}

type LastMessage struct {
	ID           string    `json:"id"`
	SenderUserID string    `json:"senderUserId"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"createdAt"`
}

type SwipeResponse struct {
	Matched bool          `json:"matched"`
	Match   *MatchSummary `json:"match,omitempty"`
}

type MatchesResponse struct {
	Matches []MatchSummary `json:"matches"`
}

type storedMatch struct {
	ID             string
	ConversationID string
	CreatedAt      time.Time
	OtherUserID    string
	LastMessage    *LastMessage
	UnreadCount    int
}
