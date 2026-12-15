package safety

import (
	"errors"
	"time"
)

// Reasons accepted for a report.
var Reasons = []string{"fake_profile", "inappropriate_content", "harassment", "spam", "underage", "other"}

// FlagThreshold is the number of distinct reporters after which a profile is
// automatically removed from discovery pending human review.
const FlagThreshold = 3

var (
	ErrSelfAction    = errors.New("cannot target yourself")
	ErrUserNotFound  = errors.New("user not found")
	ErrInvalidReason = errors.New("invalid report reason")
	ErrDetailsLength = errors.New("details too long")
	ErrAlreadyReport = errors.New("already reported")
	ErrNotBlocked    = errors.New("user not blocked")
)

type BlockRequest struct {
	UserID string `json:"userId" binding:"required,uuid"`
}

type ReportRequest struct {
	UserID  string `json:"userId" binding:"required,uuid"`
	Reason  string `json:"reason" binding:"required,max=32"`
	Details string `json:"details" binding:"max=4000"`
}

type BlockedUser struct {
	UserID    string    `json:"userId"`
	FirstName string    `json:"firstName"`
	BlockedAt time.Time `json:"blockedAt"`
}
