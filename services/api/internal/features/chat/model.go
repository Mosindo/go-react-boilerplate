package chat

import "time"

const MaxMessageRunes = 2000

type UserSummary struct {
	UserID    string  `json:"userId"`
	FirstName string  `json:"firstName"`
	Age       int     `json:"age"`
	PhotoURL  *string `json:"photoUrl"`
}

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	SenderID       string    `json:"senderId"`
	Body           string    `json:"body"`
	CreatedAt      time.Time `json:"createdAt"`
}

type ConversationSummary struct {
	ID          string      `json:"id"`
	MatchID     string      `json:"matchId"`
	MatchedAt   time.Time   `json:"matchedAt"`
	User        UserSummary `json:"user"`
	LastMessage *Message    `json:"lastMessage"`
	UnreadCount int         `json:"unreadCount"`
}

type ConversationPage struct {
	Conversations []ConversationSummary `json:"conversations"`
	NextCursor    *string               `json:"nextCursor"`
}

type MessagePage struct {
	Messages        []Message  `json:"messages"`
	OtherLastReadAt *time.Time `json:"otherLastReadAt"`
	NextCursor      *string    `json:"nextCursor"`
}

type SendMessageRequest struct {
	Body string `json:"body"`
}

// summaryRow is a conversation as loaded from the database.
type summaryRow struct {
	ID             string
	MatchID        string
	MatchedAt      time.Time
	OtherUserID    string
	OtherFirstName string
	OtherBirthdate *time.Time
	OtherPhotoKey  *string
	LastMessage    *Message
	UnreadCount    int
	SortAt         time.Time
}

// participation is the caller's membership in a conversation.
type participation struct {
	OtherUserID string
	HiddenAt    *time.Time
}
