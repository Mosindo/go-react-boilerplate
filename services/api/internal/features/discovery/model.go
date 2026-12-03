package discovery

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	DirectionLike = "like"
	DirectionPass = "pass"

	DefaultBatch   = 10
	MaxBatch       = 30
	MaxExcludedIDs = 50
	DefaultLikes   = 20
	MaxLikes       = 50
)

type DiscoverResponse struct {
	Profiles []profiles.PublicProfile `json:"profiles"`
}

type SwipeRequest struct {
	TargetID  string `json:"targetId" binding:"required,uuid"`
	Direction string `json:"direction" binding:"required,oneof=like pass"`
}

type MatchCreated struct {
	ID        string                 `json:"id"`
	User      profiles.PublicProfile `json:"user"`
	CreatedAt time.Time              `json:"createdAt"`
}

type SwipeResponse struct {
	Direction string        `json:"direction"`
	Matched   bool          `json:"matched"`
	Match     *MatchCreated `json:"match,omitempty"`
}

type ReceivedLike struct {
	Profile profiles.PublicProfile `json:"profile"`
	LikedAt time.Time              `json:"likedAt"`
}

type LikesResponse struct {
	Likes      []ReceivedLike `json:"likes"`
	NextCursor *string        `json:"nextCursor"`
}

type viewerState struct {
	HasProfile     bool
	HasPreferences bool
	PhotoCount     int
	FirstName      string
}

type swipeOutcome struct {
	MatchID        string
	MatchCreatedAt time.Time
	// ReverseDirection is the target's earlier decision about the swiper, if any.
	ReverseDirection string
}

type likeRow struct {
	UserID  string
	LikedAt time.Time
}
