package notifications

import (
	"encoding/json"
	"time"
)

type Notification struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	Title     string          `json:"title"`
	Body      string          `json:"body"`
	Data      json.RawMessage `json:"data"`
	ReadAt    *time.Time      `json:"readAt"`
	CreatedAt time.Time       `json:"createdAt"`
}

type ListResponse struct {
	Notifications []Notification `json:"notifications"`
	NextCursor    string         `json:"nextCursor,omitempty"`
}

// Badges powers the tab-bar counters in a single round-trip.
type Badges struct {
	UnreadNotifications int `json:"unreadNotifications"`
	UnreadMessages      int `json:"unreadMessages"`
	LikesReceived       int `json:"likesReceived"`
}
