package matching

import "time"

const (
	ActionLike = "like"
	ActionPass = "pass"
)

type Match struct {
	ID        string
	UserAID   string
	UserBID   string
	CreatedAt time.Time
}

// OtherUser returns the counterpart of userID in the match.
func (m Match) OtherUser(userID string) string {
	if m.UserAID == userID {
		return m.UserBID
	}
	return m.UserAID
}

type SwipeRequest struct {
	TargetUserID string `json:"targetUserId" binding:"required,max=36"`
	Action       string `json:"action" binding:"required,max=8"`
}

type MatchedUser struct {
	UserID    string  `json:"userId"`
	FirstName string  `json:"firstName"`
	PhotoURL  *string `json:"photoUrl"`
}

type MatchResponse struct {
	ID        string      `json:"id"`
	CreatedAt time.Time   `json:"createdAt"`
	User      MatchedUser `json:"user"`
}

type SwipeResponse struct {
	Action string         `json:"action"`
	Match  *MatchResponse `json:"match"`
}
