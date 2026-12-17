package chat

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	MaxMessageRunes = 2000
	maxUnreadCount  = 99
)

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	SenderID       string    `json:"senderId"`
	Body           string    `json:"body"`
	CreatedAt      time.Time `json:"createdAt"`
	ClientID       string    `json:"clientId,omitempty"`
}

type MessagePreview struct {
	ID        string    `json:"id"`
	SenderID  string    `json:"senderId"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}

type Conversation struct {
	ID              string           `json:"id"`
	MatchID         string           `json:"matchId"`
	User            profiles.Summary `json:"user"`
	LastMessage     *MessagePreview  `json:"lastMessage"`
	UnreadCount     int              `json:"unreadCount"`
	OtherLastReadAt *time.Time       `json:"otherLastReadAt"`
	CreatedAt       time.Time        `json:"createdAt"`
	ActivityAt      time.Time        `json:"activityAt"`
}

type ConversationsResponse struct {
	Conversations       []Conversation `json:"conversations"`
	UnreadConversations int            `json:"unreadConversations"`
	NextCursor          *string        `json:"nextCursor"`
}

type MessagesResponse struct {
	Messages        []Message  `json:"messages"`
	OtherLastReadAt *time.Time `json:"otherLastReadAt"`
	NextCursor      *string    `json:"nextCursor"`
}

type SendMessageRequest struct {
	Body     string `json:"body" binding:"required,max=8000"`
	ClientID string `json:"clientId" binding:"omitempty,max=64"`
}

type StoredConversation struct {
	ID              string
	MatchID         string
	OtherUserID     string
	CreatedAt       time.Time
	ActivityAt      time.Time
	OtherLastReadAt *time.Time
	UnreadCount     int
	LastMessage     *MessagePreview
}

type Membership struct {
	ConversationID string
	MatchID        string
	OtherUserID    string
	ClearedAt      *time.Time
	OtherLastRead  *time.Time
}
