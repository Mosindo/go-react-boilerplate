package notifications

import "time"

const (
	TypeMatch   = "match"
	TypeMessage = "message"
)

// Data carries the identifiers a client needs to open the related screen.
type Data struct {
	MatchID string `json:"matchId,omitempty"`
	UserID  string `json:"userId,omitempty"`
}

type Notification struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Data      Data      `json:"data"`
	IsRead    bool      `json:"isRead"`
	CreatedAt time.Time `json:"createdAt"`
	UserID    string    `json:"-"`
}

type ListResponse struct {
	Notifications []Notification `json:"notifications"`
	UnreadCount   int            `json:"unreadCount"`
}

// New describes a notification to create.
type New struct {
	UserID string
	Type   string
	Title  string
	Body   string
	Data   Data
}
