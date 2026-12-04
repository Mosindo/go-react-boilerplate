package notifications

import "time"

const (
	TypeMatch  = "match"
	TypeSystem = "system"
)

type Notification struct {
	ID        string            `json:"id"`
	Type      string            `json:"type"`
	Title     string            `json:"title"`
	Body      string            `json:"body"`
	Data      map[string]string `json:"data"`
	IsRead    bool              `json:"isRead"`
	CreatedAt time.Time         `json:"createdAt"`
	ReadAt    *time.Time        `json:"readAt,omitempty"`
}

type NotificationsResponse struct {
	Notifications []Notification `json:"notifications"`
	HasMore       bool           `json:"hasMore"`
}

type Badges struct {
	UnreadNotifications int `json:"unreadNotifications"`
	UnreadConversations int `json:"unreadConversations"`
}
