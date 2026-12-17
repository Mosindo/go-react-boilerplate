package moderation

import (
	"time"

	"example.com/api/internal/features/profiles"
)

// AutoHideThreshold: once this many distinct members have an open report
// against someone, the profile is hidden from discovery pending review.
const AutoHideThreshold = 3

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
	User      profiles.Summary `json:"user"`
	BlockedAt time.Time        `json:"blockedAt"`
}

type BlocksResponse struct {
	Blocks []BlockedUser `json:"blocks"`
}

type StoredBlock struct {
	UserID    string
	BlockedAt time.Time
}
