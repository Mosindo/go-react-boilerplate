package chat

import "time"

const (
	MaxMessageRunes     = 2000
	DefaultMessagesPage = 30
	MaxMessagesPage     = 100
)

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	SenderID       string    `json:"senderId"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"createdAt"`
}

// Access describes the caller's membership in a conversation.
type Access struct {
	ConversationID string
	MatchID        string
	PeerID         string
	PeerLastReadAt *time.Time
	MyLastReadAt   *time.Time
}

type SendMessageRequest struct {
	Content string `json:"content" binding:"required,max=8000"`
}

type MessagesResponse struct {
	Messages       []Message  `json:"messages"`
	HasMore        bool       `json:"hasMore"`
	PeerLastReadAt *time.Time `json:"peerLastReadAt"`
}

type ReadEvent struct {
	ConversationID string    `json:"conversationId"`
	ReaderID       string    `json:"readerId"`
	ReadAt         time.Time `json:"readAt"`
}
