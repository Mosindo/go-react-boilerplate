package discovery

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

type CandidatesResponse struct {
	Candidates []profiles.Card `json:"candidates"`
}

type MatchInfo struct {
	ID        string           `json:"id"`
	CreatedAt time.Time        `json:"createdAt"`
	User      profiles.Summary `json:"user"`
}

type SwipeResponse struct {
	Matched bool       `json:"matched"`
	Match   *MatchInfo `json:"match"`
}

type swipeResult struct {
	Matched   bool
	MatchID   string
	CreatedAt time.Time
}
