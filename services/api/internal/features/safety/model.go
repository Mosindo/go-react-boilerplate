package safety

import (
	"time"

	"example.com/api/internal/features/profiles"
)

var ReportReasons = []string{"fake_profile", "inappropriate_content", "harassment", "spam", "underage", "other"}

const MaxReportDetailsRunes = 1000

type BlockRequest struct {
	UserID string `json:"userId" binding:"required,uuid"`
}

type ReportRequest struct {
	UserID  string `json:"userId" binding:"required,uuid"`
	Reason  string `json:"reason" binding:"required"`
	Details string `json:"details"`
}

type BlockedUser struct {
	User      profiles.Summary `json:"user"`
	BlockedAt time.Time        `json:"blockedAt"`
}

type BlocksResponse struct {
	Blocks []BlockedUser `json:"blocks"`
}

type blockRow struct {
	UserID    string
	BlockedAt time.Time
}
