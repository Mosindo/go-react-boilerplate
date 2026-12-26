package safety

import "time"

var ReportReasons = []string{"fake_profile", "inappropriate_content", "harassment", "scam", "underage", "other"}

type BlockRequest struct {
	UserID string `json:"userId" binding:"required,max=36"`
}

type ReportRequest struct {
	UserID  string `json:"userId" binding:"required,max=36"`
	Reason  string `json:"reason" binding:"required,max=40"`
	Details string `json:"details" binding:"max=4000"`
}

type BlockedUser struct {
	UserID    string    `json:"userId"`
	FirstName string    `json:"firstName"`
	PhotoURL  *string   `json:"photoUrl"`
	BlockedAt time.Time `json:"blockedAt"`
}

// EndedMatch is a former match that can still be reported.
type EndedMatch struct {
	MatchID   string    `json:"matchId"`
	UserID    string    `json:"userId"`
	FirstName string    `json:"firstName"`
	MatchedAt time.Time `json:"matchedAt"`
	EndedAt   time.Time `json:"endedAt"`
}

type EndedMatchesResponse struct {
	Matches []EndedMatch `json:"matches"`
}

// ReportedMessage is a message exchanged between a reporter and the person
// they reported, shown to moderators only.
type ReportedMessage struct {
	FromReported bool
	Body         string
	CreatedAt    time.Time
}

type BlocksResponse struct {
	Blocks []BlockedUser `json:"blocks"`
}

type blockedRow struct {
	BlockedUser
	PhotoID *string
}
