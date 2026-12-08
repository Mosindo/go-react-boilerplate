package chat

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const (
	MaxMessageRunes = 2000

	EventMessageNew  = "message.new"
	EventMessageRead = "message.read"
	EventMatchEnded  = "match.ended"
)

type Message struct {
	ID        string    `json:"id"`
	MatchID   string    `json:"matchId"`
	SenderID  string    `json:"senderId"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}

type MatchSummary struct {
	ID          string           `json:"id"`
	CreatedAt   time.Time        `json:"createdAt"`
	User        profiles.Summary `json:"user"`
	LastMessage *Message         `json:"lastMessage"`
	UnreadCount int              `json:"unreadCount"`
}

type MatchesResponse struct {
	Matches    []MatchSummary `json:"matches"`
	NextCursor *string        `json:"nextCursor"`
}

type MessagesResponse struct {
	// Messages are ordered newest first.
	Messages []Message `json:"messages"`
	// OtherLastReadAt lets clients render read receipts: a message sent by the
	// viewer is read when its createdAt <= OtherLastReadAt.
	OtherLastReadAt *time.Time `json:"otherLastReadAt"`
	NextCursor      *string    `json:"nextCursor"`
}

type SendMessageRequest struct {
	Body string `json:"body" binding:"required"`
}

type ReadEvent struct {
	MatchID string    `json:"matchId"`
	UserID  string    `json:"userId"`
	ReadAt  time.Time `json:"readAt"`
}

type MatchEndedEvent struct {
	MatchID string `json:"matchId"`
}

type matchRow struct {
	ID          string
	OtherUserID string
	CreatedAt   time.Time
	ActivityAt  time.Time
	LastMessage *Message
	UnreadCount int
}

type membership struct {
	MatchID         string
	OtherUserID     string
	CreatedAt       time.Time
	OtherLastReadAt *time.Time
}
