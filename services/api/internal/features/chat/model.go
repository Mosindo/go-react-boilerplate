package chat

import "time"

type Peer struct {
	ID        string `json:"id"`
	FirstName string `json:"firstName"`
	Age       int    `json:"age"`
	PhotoURL  string `json:"photoUrl"`
	IsDemo    bool   `json:"isDemo"`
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
	SortAt         time.Time  `json:"sortAt"`
}

type ConversationsResponse struct {
	Conversations []Conversation `json:"conversations"`
	NextCursor    *string        `json:"nextCursor"`
}

type MessagesResponse struct {
	// Newest first; NextCursor fetches older messages.
	Messages       []Message  `json:"messages"`
	NextCursor     *string    `json:"nextCursor"`
	PeerLastReadAt *time.Time `json:"peerLastReadAt"`
}

type SendMessageRequest struct {
	Body string `json:"body" binding:"required,max=4000"`
	// ClientID is echoed back so the client can reconcile optimistic messages.
	ClientID string `json:"clientId" binding:"max=64"`
}

type SendMessageResponse struct {
	Message  Message `json:"message"`
	ClientID string  `json:"clientId,omitempty"`
}

type ReadReceipt struct {
	ConversationID string    `json:"conversationId"`
	UserID         string    `json:"userId"`
	ReadAt         time.Time `json:"readAt"`
}
