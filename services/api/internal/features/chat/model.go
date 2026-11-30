package chat

import (
	"time"

	"example.com/api/internal/features/profiles"
)

type Message struct {
	ID        string    `json:"id"`
	MatchID   string    `json:"matchId"`
	SenderID  string    `json:"senderId"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}

type Conversation struct {
	MatchID         string                 `json:"matchId"`
	MatchedAt       time.Time              `json:"matchedAt"`
	Profile         profiles.PublicProfile `json:"profile"`
	LastMessage     *Message               `json:"lastMessage"`
	UnreadCount     int                    `json:"unreadCount"`
	OtherLastReadAt *time.Time             `json:"otherLastReadAt"`
}

type ConversationsResponse struct {
	Conversations []Conversation `json:"conversations"`
}

type MessagesResponse struct {
	Messages   []Message `json:"messages"`
	NextCursor *string   `json:"nextCursor"`
}

type SendMessageRequest struct {
	Body string `json:"body" binding:"required,max=8000"`
}

type ReadEvent struct {
	MatchID string    `json:"matchId"`
	UserID  string    `json:"userId"`
	ReadAt  time.Time `json:"readAt"`
}
