package safety

import "time"

var ReportReasons = []string{"fake_profile", "inappropriate_content", "harassment", "spam", "underage", "other"}

// ReviewThreshold is the number of distinct reporters (over 30 days) after
// which an account is hidden from discovery pending human review.
const ReviewThreshold = 3

type BlockRequest struct {
	UserID string `json:"userId" binding:"required,uuid"`
}

type ReportRequest struct {
	UserID  string `json:"userId" binding:"required,uuid"`
	Reason  string `json:"reason" binding:"required,oneof=fake_profile inappropriate_content harassment spam underage other"`
	Details string `json:"details" binding:"max=2000"`
}

type BlockedUser struct {
	ID        string    `json:"id"`
	FirstName string    `json:"firstName"`
	PhotoURL  string    `json:"photoUrl"`
	BlockedAt time.Time `json:"blockedAt"`
}

type BlocksResponse struct {
	Blocks []BlockedUser `json:"blocks"`
}

type ReportResponse struct {
	ID string `json:"id"`
}
