package discovery

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	DirectionLike = "like"
	DirectionPass = "pass"
)

type FeedResponse struct {
	Profiles []profiles.Card `json:"profiles"`
}

type SwipeRequest struct {
	TargetUserID string `json:"targetUserId" binding:"required,len=36"`
	Direction    string `json:"direction" binding:"required,oneof=like pass"`
}

type MatchInfo struct {
	ID        string        `json:"id"`
	CreatedAt time.Time     `json:"createdAt"`
	Profile   profiles.Card `json:"profile"`
}

type SwipeResponse struct {
	Matched bool       `json:"matched"`
	Match   *MatchInfo `json:"match,omitempty"`
}

type createdMatch struct {
	ID        string
	CreatedAt time.Time
}
