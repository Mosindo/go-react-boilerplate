package matching

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	ActionLike = "like"
	ActionPass = "pass"
)

type SwipeRequest struct {
	TargetUserID string `json:"targetUserId" binding:"required,uuid"`
	Action       string `json:"action" binding:"required,oneof=like pass"`
}

type SwipeResult struct {
	Action        string        `json:"action"`
	AlreadySwiped bool          `json:"alreadySwiped"`
	Matched       bool          `json:"matched"`
	Match         *MatchSummary `json:"match,omitempty"`
}

type Partner struct {
	UserID    string          `json:"userId"`
	FirstName string          `json:"firstName"`
	Age       int             `json:"age"`
	Photo     *profiles.Photo `json:"photo"`
}

type MessagePreview struct {
	ID        string     `json:"id"`
	Body      string     `json:"body"`
	SenderID  string     `json:"senderId"`
	CreatedAt time.Time  `json:"createdAt"`
	ReadAt    *time.Time `json:"readAt"`
}

type MatchSummary struct {
	ID             string          `json:"id"`
	CreatedAt      time.Time       `json:"createdAt"`
	LastActivityAt time.Time       `json:"lastActivityAt"`
	Partner        Partner         `json:"partner"`
	LastMessage    *MessagePreview `json:"lastMessage"`
	UnreadCount    int             `json:"unreadCount"`
}

type storedMatch struct {
	ID             string
	CreatedAt      time.Time
	LastActivityAt time.Time
	PartnerID      string
	FirstName      string
	Birthdate      time.Time
	Photo          *profiles.StoredPhoto
	LastMessage    *MessagePreview
	UnreadCount    int
}
