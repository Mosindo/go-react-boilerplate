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

type DiscoverProfile struct {
	profiles.PublicProfile
	LikedYou        bool `json:"likedYou"`
	SharedInterests int  `json:"sharedInterests"`
}

type DiscoverResponse struct {
	Profiles []DiscoverProfile `json:"profiles"`
	// Reason explains an empty feed so the client can guide the user.
	Reason string `json:"reason,omitempty"`
}

type MatchSummary struct {
	ID      string                 `json:"id"`
	Profile profiles.PublicProfile `json:"profile"`
}

type SwipeResponse struct {
	Matched bool          `json:"matched"`
	Match   *MatchSummary `json:"match,omitempty"`
}

type LikeReceived struct {
	profiles.PublicProfile
	LikedAt time.Time `json:"likedAt"`
}

type LikesResponse struct {
	Likes []LikeReceived `json:"likes"`
}
