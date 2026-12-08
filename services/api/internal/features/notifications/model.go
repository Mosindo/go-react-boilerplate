package notifications

import (
	"encoding/json"
	"time"
)

const (
	TypeMatch   = "match"
	TypeMessage = "message"
)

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

// Input is what other features hand to Notify.
type Input struct {
	UserID string
	Type   string
	// RefID groups notifications: while unread, a new notification with the same
	// (user, type, ref) replaces the previous one instead of piling up.
	RefID string
	Title string
	Body  string
	Data  map[string]string
}

type ListResponse struct {
	Notifications []Notification `json:"notifications"`
	NextCursor    *string        `json:"nextCursor"`
}

type UnreadCountResponse struct {
	Count int `json:"count"`
}
