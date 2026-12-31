package notifications

import "time"

const (
	TypeMatchNew     = "match.new"
	TypeLikeReceived = "like.received"
	TypeMessageNew   = "message.new" // phone push only, never stored
	defaultPageSize  = 20
	maxPageSize      = 50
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

type PushTokenRequest struct {
	Token string `json:"token" binding:"required"`
}

type ListResponse struct {
	Notifications []Notification `json:"notifications"`
	NextCursor    *string        `json:"nextCursor"`
}
