package chat

import "time"

const MaxMessageRunes = 2000

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	SenderID       string    `json:"senderId"`
	Body           string    `json:"body"`
	CreatedAt      time.Time `json:"createdAt"`
}

type Participant struct {
	UserID    string  `json:"userId"`
	FirstName string  `json:"firstName"`
	Age       int     `json:"age"`
	PhotoURL  *string `json:"photoUrl"`
	IsDemo    bool    `json:"isDemo"`
}

type Conversation struct {
	ID              string      `json:"id"`
	MatchID         string      `json:"matchId"`
	MatchedAt       time.Time   `json:"matchedAt"`
	Other           Participant `json:"other"`
	LastMessage     *Message    `json:"lastMessage"`
	UnreadCount     int         `json:"unreadCount"`
	OtherLastReadAt *time.Time  `json:"otherLastReadAt"`
}

type ConversationsResponse struct {
	Conversations []Conversation `json:"conversations"`
}

type MessagesResponse struct {
	Messages        []Message  `json:"messages"`
	OtherLastReadAt *time.Time `json:"otherLastReadAt"`
	NextCursor      *string    `json:"nextCursor"`
}

type SendMessageRequest struct {
	Body string `json:"body" binding:"required,max=8000"`
}

type ReadEvent struct {
	ConversationID string    `json:"conversationId"`
	ReaderID       string    `json:"readerId"`
	ReadAt         time.Time `json:"readAt"`
}

type membership struct {
	OtherUserID string
	ClearedAt   *time.Time
	OtherReadAt *time.Time
}

type conversationRow struct {
	Conversation
	OtherBirthdate time.Time
}
