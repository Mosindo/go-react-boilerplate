package safety

import (
	"time"

	"example.com/api/internal/features/photos"
)

var ReportReasons = []string{"fake_profile", "inappropriate_content", "harassment", "spam", "underage", "other"}

type BlockRequest struct {
	UserID string `json:"userId" binding:"required,uuid"`
}

type ReportRequest struct {
	UserID  string `json:"userId" binding:"required,uuid"`
	Reason  string `json:"reason" binding:"required,oneof=fake_profile inappropriate_content harassment spam underage other"`
	Details string `json:"details" binding:"max=4000"`
}

type BlockedUser struct {
	UserID    string       `json:"userId"`
	FirstName string       `json:"firstName"`
	Photo     *photos.View `json:"photo"`
	BlockedAt time.Time    `json:"blockedAt"`
}

type BlocksResponse struct {
	Blocks []BlockedUser `json:"blocks"`
}

type ReportResponse struct {
	ID      string `json:"id"`
	Blocked bool   `json:"blocked"`
}

// EndedMatch identifies a match removed by a block, so both sides can be told.
type EndedMatch struct {
	MatchID        string
	ConversationID string
}

type blockRow struct {
	UserID    string
	FirstName string
	BlockedAt time.Time
}
