package chat

import "time"

const (
	MaxMessageRunes      = 2000
	DefaultMessagesLimit = 30
	MaxMessagesLimit     = 100
)

type Message struct {
	ID             string
	ConversationID string
	SenderUserID   string
	Content        string
	CreatedAt      time.Time
}

type Peer struct {
	UserID    string
	FirstName string
	PhotoID   string
}

type Conversation struct {
	ID          string
	MatchID     string
	MatchedAt   time.Time
	Peer        Peer
	LastMessage *Message
	UnreadCount int
}

// Access describes the caller's membership in a conversation.
type Access struct {
	ConversationID string
	MatchID        string
	PeerUserID     string
	ClearedAt      *time.Time
	PeerLastReadAt *time.Time
}

type MessagePage struct {
	Messages       []Message
	HasMore        bool
	PeerLastReadAt *time.Time
}

// ---- HTTP payloads ----

type SendMessageRequest struct {
	Content string `json:"content" binding:"required"`
}

type MessageResponse struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	SenderUserID   string    `json:"senderUserId"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"createdAt"`
}

type PeerResponse struct {
	UserID    string  `json:"userId"`
	FirstName string  `json:"firstName"`
	PhotoURL  *string `json:"photoUrl"`
}

type ConversationResponse struct {
	ID          string           `json:"id"`
	MatchID     string           `json:"matchId"`
	MatchedAt   time.Time        `json:"matchedAt"`
	Peer        PeerResponse     `json:"peer"`
	LastMessage *MessageResponse `json:"lastMessage"`
	UnreadCount int              `json:"unreadCount"`
}

type ConversationsResponse struct {
	Conversations []ConversationResponse `json:"conversations"`
}

type MessagesResponse struct {
	Messages       []MessageResponse `json:"messages"`
	HasMore        bool              `json:"hasMore"`
	PeerLastReadAt *time.Time        `json:"peerLastReadAt"`
}
