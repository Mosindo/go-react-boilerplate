package discovery

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	ActionLike = "like"
	ActionPass = "pass"

	defaultFeedSize = 10
	maxFeedSize     = 20
	candidatePool   = 60
	maxExcluded     = 50
	defaultLikes    = 20
	maxLikes        = 50
)

type SwipeRequest struct {
	TargetUserID string `json:"targetUserId" binding:"required,max=36"`
	Action       string `json:"action" binding:"required,oneof=like pass"`
}

type MatchInfo struct {
	MatchID        string                 `json:"matchId"`
	ConversationID string                 `json:"conversationId"`
	Profile        profiles.PublicProfile `json:"profile"`
}

type SwipeResponse struct {
	Matched bool       `json:"matched"`
	Match   *MatchInfo `json:"match"`
}

type FeedResponse struct {
	Profiles []profiles.PublicProfile `json:"profiles"`
}

type LikedProfile struct {
	profiles.PublicProfile
	LikedAt time.Time `json:"likedAt"`
}

type LikesResponse struct {
	Profiles   []LikedProfile `json:"profiles"`
	NextCursor *string        `json:"nextCursor"`
}

// Candidate is a discovery profile before ranking.
type Candidate struct {
	Profile      profiles.PublicProfile
	LastActiveAt time.Time
	DistanceKm   *float64
	MaxDistance  int
}

type swipeResult struct {
	Matched bool
	// Declined: the target had already passed on the swiper.
	Declined       bool
	MatchID        string
	ConversationID string
}
