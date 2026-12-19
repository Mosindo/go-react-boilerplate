package matches

import (
	"time"

	"example.com/api/internal/features/profiles"
)

const MaxMessageRunes = 2000

type Peer struct {
	UserID    string  `json:"userId"`
	FirstName string  `json:"firstName"`
	Age       int     `json:"age"`
	PhotoURL  *string `json:"photoUrl"`
}

type LastMessage struct {
	Body      string    `json:"body"`
	SenderID  string    `json:"senderId"`
	CreatedAt time.Time `json:"createdAt"`
}

type MatchSummary struct {
	ID          string       `json:"id"`
	Peer        Peer         `json:"peer"`
	CreatedAt   time.Time    `json:"createdAt"`
	LastMessage *LastMessage `json:"lastMessage"`
	UnreadCount int          `json:"unreadCount"`
}

type MatchesResponse struct {
	Matches []MatchSummary `json:"matches"`
	HasMore bool           `json:"hasMore"`
}

type MatchDetail struct {
	ID        string        `json:"id"`
	CreatedAt time.Time     `json:"createdAt"`
	Profile   profiles.Card `json:"profile"`
}

type Message struct {
	ID        string    `json:"id"`
	MatchID   string    `json:"matchId"`
	SenderID  string    `json:"senderId"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
	Read      bool      `json:"read"`
}

type MessagesResponse struct {
	Messages       []Message  `json:"messages"`
	HasMore        bool       `json:"hasMore"`
	PeerLastReadAt *time.Time `json:"peerLastReadAt"`
}

type SendMessageRequest struct {
	Body string `json:"body" binding:"required,max=8000"`
}

type ReadReceipt struct {
	MatchID  string    `json:"matchId"`
	ReaderID string    `json:"readerId"`
	ReadAt   time.Time `json:"readAt"`
}

// membership describes the caller's view of a conversation.
type membership struct {
	PeerID         string
	CreatedAt      time.Time
	ClearedAt      *time.Time
	PeerLastReadAt *time.Time
}

type summaryRow struct {
	MatchSummary
	PhotoID *string
}
