package moderation

import "time"

var Reasons = []string{"fake_profile", "inappropriate_content", "harassment", "spam", "underage", "other"}

const maxDetailsRunes = 1000

type BlockedUser struct {
	UserID    string    `json:"userId"`
	FirstName string    `json:"firstName"`
	BlockedAt time.Time `json:"blockedAt"`
}

type BlockRequest struct {
	UserID string `json:"userId" binding:"required,max=64"`
}

type ReportRequest struct {
	UserID  string `json:"userId" binding:"required,max=64"`
	Reason  string `json:"reason" binding:"required,max=40"`
	Details string `json:"details" binding:"max=4000"`
}

type ReportResponse struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}
