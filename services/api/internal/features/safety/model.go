package safety

import "time"

// Report reasons.
var Reasons = []string{"fake_profile", "inappropriate_content", "harassment", "spam", "underage", "other"}

const (
	// ReviewThreshold is the number of distinct open reports that hides a
	// profile from discovery until a moderator reviews it.
	ReviewThreshold = 3
	MaxDetailsRunes = 1000
)

type BlockRequest struct {
	UserID string `json:"userId"`
}

type ReportRequest struct {
	UserID  string `json:"userId"`
	Reason  string `json:"reason"`
	Details string `json:"details"`
}

type BlockedUser struct {
	UserID    string    `json:"userId"`
	FirstName string    `json:"firstName"`
	BlockedAt time.Time `json:"blockedAt"`
}
