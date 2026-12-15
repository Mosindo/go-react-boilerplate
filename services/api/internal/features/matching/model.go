package matching

import (
	"errors"
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	ActionLike = "like"
	ActionPass = "pass"
)

var (
	ErrProfileIncomplete = errors.New("complete your profile (details, preferences and at least one photo) first")
	ErrInvalidAction     = errors.New("invalid swipe action")
	ErrSelfSwipe         = errors.New("cannot swipe yourself")
	ErrTargetUnavailable = errors.New("profile unavailable")
	ErrAlreadySwiped     = errors.New("profile already swiped")
	ErrMatchNotFound     = errors.New("match not found")
)

// Candidate is a discovery candidate with the signals used for ranking.
type Candidate struct {
	UserID          string
	DistanceKm      *float64
	SharedInterests int
	LikedMe         bool
	LastActiveAt    time.Time
}

type SwipeRequest struct {
	TargetUserID string `json:"targetUserId" binding:"required,uuid"`
	Action       string `json:"action" binding:"required,oneof=like pass"`
}

type MatchUser struct {
	UserID    string `json:"userId"`
	FirstName string `json:"firstName"`
	Age       int    `json:"age"`
	PhotoURL  string `json:"photoUrl"`
	IsDemo    bool   `json:"isDemo"`
}

type LastMessage struct {
	Body      string    `json:"body"`
	SenderID  string    `json:"senderId"`
	CreatedAt time.Time `json:"createdAt"`
}

type Match struct {
	ID              string       `json:"id"`
	CreatedAt       time.Time    `json:"createdAt"`
	User            MatchUser    `json:"user"`
	LastMessage     *LastMessage `json:"lastMessage"`
	UnreadCount     int          `json:"unreadCount"`
	OtherLastReadAt *time.Time   `json:"otherLastReadAt"`
}

type SwipeResult struct {
	Matched bool        `json:"matched"`
	Match   *SwipeMatch `json:"match"`
}

type SwipeMatch struct {
	ID      string        `json:"id"`
	Profile profiles.Card `json:"profile"`
}

// StoredMatchRow is the raw row behind a Match list item.
type StoredMatchRow struct {
	ID              string
	CreatedAt       time.Time
	OtherUserID     string
	OtherFirstName  string
	OtherBirthdate  time.Time
	OtherIsDemo     bool
	OtherPhotoKey   *string
	LastBody        *string
	LastSenderID    *string
	LastCreatedAt   *time.Time
	UnreadCount     int
	OtherLastReadAt *time.Time
}

type CreatedMatch struct {
	ID string
}
