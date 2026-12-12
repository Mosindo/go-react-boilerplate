package chat

import (
	"time"

	"example.com/api/internal/features/photos"
)

const (
	MaxMessageLen       = 2000
	DefaultMessagePage  = 30
	MaxMessagePage      = 100
	DefaultMatchesPage  = 20
	MaxMatchesPage      = 50
	EventMessageCreated = "message.created"
	EventMessagesRead   = "messages.read"
	EventMatchCreated   = "match.created"
	EventMatchRemoved   = "match.removed"
	EventNotification   = "notification.created"
)

type MatchUser struct {
	UserID    string        `json:"userId"`
	FirstName string        `json:"firstName"`
	Age       int           `json:"age"`
	Photo     *photos.Photo `json:"photo"`
	IsDemo    bool          `json:"isDemo"`
}

type Message struct {
	ID           string    `json:"id"`
	MatchID      string    `json:"matchId"`
	SenderUserID string    `json:"senderUserId"`
	Body         string    `json:"body"`
	CreatedAt    time.Time `json:"createdAt"`
	Read         bool      `json:"read"`
}

type MatchSummary struct {
	ID          string    `json:"id"`
	CreatedAt   time.Time `json:"createdAt"`
	User        MatchUser `json:"user"`
	LastMessage *Message  `json:"lastMessage"`
	UnreadCount int       `json:"unreadCount"`
}

type MatchesResponse struct {
	Matches []MatchSummary `json:"matches"`
}

type MessagesResponse struct {
	Messages []Message `json:"messages"`
	HasMore  bool      `json:"hasMore"`
}

type SendMessageRequest struct {
	Body string `json:"body" binding:"required"`
}

type ReadEvent struct {
	MatchID      string    `json:"matchId"`
	ReaderUserID string    `json:"readerUserId"`
	ReadAt       time.Time `json:"readAt"`
}

// matchRow is the raw data used to build a MatchSummary.
type matchRow struct {
	ID          string
	CreatedAt   time.Time
	OtherID     string
	FirstName   string
	Birthdate   time.Time
	IsDemo      bool
	LastMessage *Message
	UnreadCount int
}
