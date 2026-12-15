package chat

import (
	"errors"
	"time"
)

const MaxMessageRunes = 2000

var (
	ErrConversationNotFound = errors.New("conversation not found")
	ErrEmptyMessage         = errors.New("message is empty")
	ErrMessageTooLong       = errors.New("message too long")
	ErrInvalidCursor        = errors.New("invalid cursor")
)

type Message struct {
	ID        string    `json:"id"`
	MatchID   string    `json:"matchId"`
	SenderID  string    `json:"senderId"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}

type MessagesResponse struct {
	Messages        []Message  `json:"messages"`
	HasMore         bool       `json:"hasMore"`
	OtherLastReadAt *time.Time `json:"otherLastReadAt"`
}

type SendMessageRequest struct {
	Body string `json:"body" binding:"required,max=8000"`
}

// Membership describes the caller's place in a conversation.
type Membership struct {
	MatchID         string
	OtherUserID     string
	HiddenAt        *time.Time
	OtherLastReadAt *time.Time
}
