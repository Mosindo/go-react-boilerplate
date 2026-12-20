package notifications

import "time"

// Notification types.
const (
	TypeMatch   = "match"
	TypeLike    = "like"
	TypeMessage = "message"
)

type Notification struct {
	ID        string            `json:"id"`
	Type      string            `json:"type"`
	Title     string            `json:"title"`
	Body      string            `json:"body"`
	Data      map[string]string `json:"data"`
	IsRead    bool              `json:"isRead"`
	CreatedAt time.Time         `json:"createdAt"`
	UserID    string            `json:"-"`
}

// New describes a notification to create.
type New struct {
	UserID string
	Type   string
	Title  string
	Body   string
	Data   map[string]string
}

type Page struct {
	Notifications []Notification `json:"notifications"`
	UnreadCount   int            `json:"unreadCount"`
	NextCursor    *string        `json:"nextCursor"`
}

type Badges struct {
	UnreadMessages      int `json:"unreadMessages"`
	UnreadNotifications int `json:"unreadNotifications"`
	LikesReceived       int `json:"likesReceived"`
}
