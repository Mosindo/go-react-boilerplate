package matching

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	ActionLike = "like"
	ActionPass = "pass"

	DefaultDiscoveryLimit = 10
	MaxDiscoveryLimit     = 20
)

type DiscoveryResponse struct {
	Profiles []profiles.Card `json:"profiles"`
}

type SwipeRequest struct {
	TargetUserID string `json:"targetUserId" binding:"required,max=36"`
	Action       string `json:"action" binding:"required,oneof=like pass"`
}

type MatchInfo struct {
	ID        string        `json:"id"`
	User      profiles.Card `json:"user"`
	CreatedAt time.Time     `json:"createdAt"`
}

type SwipeResponse struct {
	Action  string     `json:"action"`
	Matched bool       `json:"matched"`
	Match   *MatchInfo `json:"match,omitempty"`
}

type swipeOutcome struct {
	Matched   bool
	MatchID   string
	CreatedAt time.Time
}
