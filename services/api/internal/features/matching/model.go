package matching

import "example.com/api/internal/features/profiles"

const (
	ActionLike = "like"
	ActionPass = "pass"
)

type SwipeInput struct {
	TargetUserID string `json:"targetUserId" binding:"required,uuid"`
	Action       string `json:"action" binding:"required,oneof=like pass"`
}

type Match struct {
	ID             string        `json:"id"`
	ConversationID string        `json:"conversationId"`
	User           profiles.Card `json:"user"`
}

type SwipeResponse struct {
	Matched bool   `json:"matched"`
	Match   *Match `json:"match"`
}

type createdMatch struct {
	MatchID        string
	ConversationID string
}
