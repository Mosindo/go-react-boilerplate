package matches

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	DefaultMatches  = 20
	MaxMatches      = 50
	DefaultMessages = 30
	MaxMessages     = 100
	MaxMessageRunes = 2000
)

type Message struct {
	ID        string    `json:"id"`
	MatchID   string    `json:"matchId"`
	SenderID  string    `json:"senderId"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}

type Match struct {
	ID              string                 `json:"id"`
	User            profiles.PublicProfile `json:"user"`
	CreatedAt       time.Time              `json:"createdAt"`
	LastMessage     *Message               `json:"lastMessage"`
	UnreadCount     int                    `json:"unreadCount"`
	OtherLastReadAt *time.Time             `json:"otherLastReadAt"`
}

type ListResponse struct {
	Matches    []Match `json:"matches"`
	NextCursor *string `json:"nextCursor"`
}

type MessagesResponse struct {
	// Messages are returned oldest first within the page.
	Messages        []Message  `json:"messages"`
	NextCursor      *string    `json:"nextCursor"`
	OtherLastReadAt *time.Time `json:"otherLastReadAt"`
}

type SendRequest struct {
	Body string `json:"body" binding:"required,max=8000"`
}

type ReadResponse struct {
	ReadAt time.Time `json:"readAt"`
}

type UnreadResponse struct {
	Count int `json:"count"`
}

type matchRow struct {
	ID              string
	OtherID         string
	CreatedAt       time.Time
	Activity        time.Time
	LastMessage     *Message
	UnreadCount     int
	OtherLastReadAt *time.Time
}
