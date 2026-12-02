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
	TargetUserID string `json:"targetUserId" binding:"required,max=36"`
	Action       string `json:"action" binding:"required,oneof=like pass"`
}

type MatchInfo struct {
	MatchID        string    `json:"matchId"`
	ConversationID string    `json:"conversationId"`
	CreatedAt      time.Time `json:"createdAt"`
}

type SwipeResult struct {
	Matched bool                    `json:"matched"`
	Match   *MatchInfo              `json:"match,omitempty"`
	Profile *profiles.PublicProfile `json:"profile,omitempty"`
}

type ReceivedLike struct {
	LikedAt time.Time              `json:"likedAt"`
	Profile profiles.PublicProfile `json:"profile"`
}

type ReceivedLikesResponse struct {
	Likes      []ReceivedLike `json:"likes"`
	NextCursor string         `json:"nextCursor,omitempty"`
}

// storedMatch is what the repository returns when a reciprocal like creates a match.
type storedMatch struct {
	MatchID         string
	ConversationID  string
	CreatedAt       time.Time
	NotificationIDs map[string]string // user id -> notification id
}

type storedLike struct {
	UserID  string
	LikedAt time.Time
}

type endedMatch struct {
	MatchID        string
	ConversationID string
	PeerUserID     string
}
