package chat

import "time"

const (
	maxMessageRunes      = 2000
	defaultConversations = 20
	maxConversations     = 50
	defaultMessages      = 30
	maxMessages          = 100
)

type Peer struct {
	UserID    string  `json:"userId"`
	FirstName string  `json:"firstName"`
	PhotoURL  *string `json:"photoUrl"`
	IsDemo    bool    `json:"isDemo"`
}

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	SenderID       string    `json:"senderId"`
	Body           string    `json:"body"`
	CreatedAt      time.Time `json:"createdAt"`
}

type Conversation struct {
	ID             string     `json:"id"`
	MatchID        string     `json:"matchId"`
	MatchedAt      time.Time  `json:"matchedAt"`
	Peer           Peer       `json:"peer"`
	LastMessage    *Message   `json:"lastMessage"`
	UnreadCount    int        `json:"unreadCount"`
	PeerLastReadAt *time.Time `json:"peerLastReadAt"`
	LastActivityAt time.Time  `json:"lastActivityAt"`
}

type ConversationsResponse struct {
	Conversations []Conversation `json:"conversations"`
	NextCursor    *string        `json:"nextCursor"`
}

type MessagesResponse struct {
	Messages       []Message  `json:"messages"`
	NextCursor     *string    `json:"nextCursor"`
	PeerLastReadAt *time.Time `json:"peerLastReadAt"`
}

type SendMessageRequest struct {
	Body string `json:"body" binding:"required,max=8000"`
	// ClientID makes retries safe: sending again with the same id returns the
	// message already stored.
	ClientID string `json:"clientId" binding:"max=64"`
}

type ReadEvent struct {
	ConversationID string    `json:"conversationId"`
	UserID         string    `json:"userId"`
	ReadAt         time.Time `json:"readAt"`
}
