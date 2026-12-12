package discovery

import (
	"time"

	"example.com/api/internal/features/chat"
	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
)

const (
	ActionLike = "like"
	ActionPass = "pass"

	DefaultPageSize = 10
	MaxPageSize     = 20
	// candidatePool is how many eligible profiles are scored per request.
	candidatePool = 100
)

// Candidate is an eligible profile with the signals used for ranking.
type Candidate struct {
	UserID          string
	LastActiveAt    time.Time
	SharedInterests int
	DistanceKm      *float64
	LikedViewer     bool
}

type ProfilesResponse struct {
	Profiles []profiles.PublicProfile `json:"profiles"`
}

type SwipeRequest struct {
	TargetUserID string `json:"targetUserId" binding:"required,uuid"`
	Action       string `json:"action" binding:"required,oneof=like pass"`
}

type SwipeResponse struct {
	Matched bool               `json:"matched"`
	Match   *chat.MatchSummary `json:"match"`
}

// SwipeResult is what the repository reports after recording a swipe.
type SwipeResult struct {
	MatchID       string
	Notifications []notifications.Notification
}
