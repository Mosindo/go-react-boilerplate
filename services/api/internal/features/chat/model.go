package chat

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	MaxMessageRunes      = 2000
	defaultMessagesLimit = 30
	maxMessagesLimit     = 100
)

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	SenderID       string    `json:"senderId"`
	Body           string    `json:"body"`
	CreatedAt      time.Time `json:"createdAt"`
}

type conversationRow struct {
	ID              string
	MatchID         string
	MatchedAt       time.Time
	OtherUserID     string
	MyLastReadAt    *time.Time
	OtherLastReadAt *time.Time
	LastMessage     *Message
	UnreadCount     int
}

type Conversation struct {
	ID              string        `json:"id"`
	MatchID         string        `json:"matchId"`
	MatchedAt       time.Time     `json:"matchedAt"`
	Profile         profiles.Card `json:"profile"`
	LastMessage     *Message      `json:"lastMessage"`
	UnreadCount     int           `json:"unreadCount"`
	OtherLastReadAt *time.Time    `json:"otherLastReadAt"`
}

type ConversationsResponse struct {
	Conversations []Conversation `json:"conversations"`
	HasMore       bool           `json:"hasMore"`
}

type MessagesResponse struct {
	Messages        []Message  `json:"messages"`
	HasMore         bool       `json:"hasMore"`
	OtherLastReadAt *time.Time `json:"otherLastReadAt"`
}

type SendMessageRequest struct {
	Body string `json:"body" binding:"required,max=8000"`
}

type ReadEvent struct {
	ConversationID string    `json:"conversationId"`
	UserID         string    `json:"userId"`
	ReadAt         time.Time `json:"readAt"`
}
