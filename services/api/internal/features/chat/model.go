package chat

import "time"

const (
	MaxMessageRunes      = 2000
	DefaultMessagesLimit = 30
	MaxMessagesLimit     = 100
	DefaultConvLimit     = 30
	MaxConvLimit         = 50
)

type ConversationUser struct {
	UserID    string  `json:"userId"`
	FirstName string  `json:"firstName"`
	Age       int     `json:"age"`
	PhotoURL  *string `json:"photoUrl"`
}

type MessagePreview struct {
	ID        string    `json:"id"`
	SenderID  string    `json:"senderId"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}

type Conversation struct {
	ID          string           `json:"id"`
	MatchID     string           `json:"matchId"`
	MatchedAt   time.Time        `json:"matchedAt"`
	User        ConversationUser `json:"user"`
	LastMessage *MessagePreview  `json:"lastMessage"`
	UnreadCount int              `json:"unreadCount"`
}

type Message struct {
	ID              string    `json:"id"`
	ConversationID  string    `json:"conversationId"`
	SenderID        string    `json:"senderId"`
	Body            string    `json:"body"`
	ClientMessageID *string   `json:"clientMessageId"`
	CreatedAt       time.Time `json:"createdAt"`
}

type ConversationsResponse struct {
	Conversations []Conversation `json:"conversations"`
	NextCursor    *string        `json:"nextCursor"`
}

type MessagesResponse struct {
	Messages []Message `json:"messages"`
	HasMore  bool      `json:"hasMore"`
	// OtherLastReadAt lets the client display "read" on its own messages.
	OtherLastReadAt *time.Time `json:"otherLastReadAt"`
}

type SendMessageInput struct {
	Body            string `json:"body" binding:"required,max=8000"`
	ClientMessageID string `json:"clientMessageId" binding:"omitempty,uuid"`
}

type ReadEvent struct {
	ConversationID string    `json:"conversationId"`
	UserID         string    `json:"userId"`
	ReadAt         time.Time `json:"readAt"`
}

type conversationCursor struct {
	ActivityAt time.Time
	ID         string
}

type storedConversation struct {
	ActivityAt  time.Time
	ID          string
	MatchID     string
	MatchedAt   time.Time
	OtherUserID string
	LastMessage *MessagePreview
	UnreadCount int
}

type participants struct {
	OtherUserID     string
	ClearedAt       *time.Time
	OtherLastReadAt *time.Time
}
