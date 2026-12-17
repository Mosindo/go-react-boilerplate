package matches

import "example.com/api/internal/features/profiles"

const (
	ActionLike = "like"
	ActionPass = "pass"
)

type SwipeRequest struct {
	TargetUserID string `json:"targetUserId" binding:"required,uuid"`
	Action       string `json:"action" binding:"required,oneof=like pass"`
}

type MatchInfo struct {
	ID             string           `json:"id"`
	ConversationID string           `json:"conversationId"`
	User           profiles.Summary `json:"user"`
}

type SwipeResponse struct {
	Matched bool       `json:"matched"`
	Match   *MatchInfo `json:"match"`
}

// SwipeOutcome is what the repository reports after recording a swipe.
type SwipeOutcome struct {
	Matched        bool
	MatchID        string
	ConversationID string
}

type RemovedMatch struct {
	MatchID        string
	ConversationID string
	OtherUserID    string
}
