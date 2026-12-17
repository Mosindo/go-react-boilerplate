package notifications

import "time"

const (
	TypeMatch   = "match"
	TypeMessage = "message"
	TypeLike    = "like"
)

type Notification struct {
	ID        string            `json:"id"`
	Type      string            `json:"type"`
	Title     string            `json:"title"`
	Body      string            `json:"body"`
	Data      map[string]string `json:"data"`
	IsRead    bool              `json:"isRead"`
	CreatedAt time.Time         `json:"createdAt"`
	ReadAt    *time.Time        `json:"readAt"`
}

type ListResponse struct {
	Notifications []Notification `json:"notifications"`
	UnreadCount   int            `json:"unreadCount"`
	NextCursor    *string        `json:"nextCursor"`
}

type NewNotification struct {
	UserID string
	Type   string
	Title  string
	Body   string
	Data   map[string]string
	// DedupeKey, when set, skips creation if an unread notification of the
	// same type already carries data[DedupeKey] with the same value.
	DedupeKey string
}
