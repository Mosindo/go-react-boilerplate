package chat

import "time"

const MaxMessageRunes = 2000

type Message struct {
	ID        string     `json:"id"`
	MatchID   string     `json:"matchId"`
	SenderID  string     `json:"senderId"`
	Body      string     `json:"body"`
	CreatedAt time.Time  `json:"createdAt"`
	ReadAt    *time.Time `json:"readAt"`
}

type conversationRow struct {
	MatchID     string
	MatchedAt   time.Time
	OtherUserID string
	LastMessage *Message
	UnreadCount int
}

type ConversationUser struct {
	UserID    string  `json:"userId"`
	FirstName string  `json:"firstName"`
	Age       int     `json:"age"`
	PhotoURL  *string `json:"photoUrl"`
}

type Conversation struct {
	MatchID     string           `json:"matchId"`
	MatchedAt   time.Time        `json:"matchedAt"`
	User        ConversationUser `json:"user"`
	LastMessage *Message         `json:"lastMessage"`
	UnreadCount int              `json:"unreadCount"`
}

type ConversationsResponse struct {
	Conversations []Conversation `json:"conversations"`
	NextOffset    *int           `json:"nextOffset"`
}

type MessagesResponse struct {
	Messages []Message `json:"messages"`
	HasMore  bool      `json:"hasMore"`
}

type SendMessageRequest struct {
	Body string `json:"body" binding:"required,max=8000"`
}

type ReadEvent struct {
	MatchID string    `json:"matchId"`
	ReadAt  time.Time `json:"readAt"`
}
