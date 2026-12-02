package chat

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const MaxMessageRunes = 2000

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	SenderUserID   string    `json:"senderUserId"`
	Body           string    `json:"body"`
	CreatedAt      time.Time `json:"createdAt"`
}

type Conversation struct {
	ID             string                 `json:"id"`
	MatchID        string                 `json:"matchId"`
	MatchedAt      time.Time              `json:"matchedAt"`
	Peer           profiles.PublicProfile `json:"peer"`
	LastMessage    *Message               `json:"lastMessage"`
	UnreadCount    int                    `json:"unreadCount"`
	PeerLastReadAt *time.Time             `json:"peerLastReadAt"`
}

type ConversationsResponse struct {
	Conversations []Conversation `json:"conversations"`
	NextCursor    string         `json:"nextCursor,omitempty"`
}

type MessagesResponse struct {
	Messages       []Message  `json:"messages"`
	NextCursor     string     `json:"nextCursor,omitempty"`
	PeerLastReadAt *time.Time `json:"peerLastReadAt"`
}

type SendMessageRequest struct {
	Body string `json:"body" binding:"required,max=8000"`
}

type ReadResponse struct {
	ReadAt time.Time `json:"readAt"`
}

type storedConversation struct {
	ID             string
	MatchID        string
	MatchedAt      time.Time
	PeerUserID     string
	SortAt         time.Time
	LastMessage    *Message
	UnreadCount    int
	PeerLastReadAt *time.Time
}
