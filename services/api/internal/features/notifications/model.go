package notifications

import (
	"encoding/json"
	"errors"
	"time"
)

// Notification types. Users cannot create notifications themselves: they are
// produced by server-side events only.
const (
	TypeMatch   = "match"
	TypeMessage = "message"
)

var ErrNotificationNotFound = errors.New("notification not found")

type Notification struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	Title     string          `json:"title"`
	Body      string          `json:"body"`
	Data      json.RawMessage `json:"data"`
	IsRead    bool            `json:"isRead"`
	CreatedAt time.Time       `json:"createdAt"`
	ReadAt    *time.Time      `json:"readAt"`
}

type ListResponse struct {
	Notifications []Notification `json:"notifications"`
	UnreadCount   int            `json:"unreadCount"`
	HasMore       bool           `json:"hasMore"`
}
