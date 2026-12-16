package chat

import "time"

const MaxMessageRunes = 1000

type Message struct {
	ID          string     `json:"id"`
	MatchID     string     `json:"matchId"`
	SenderID    string     `json:"senderId"`
	RecipientID string     `json:"recipientId"`
	Body        string     `json:"body"`
	CreatedAt   time.Time  `json:"createdAt"`
	ReadAt      *time.Time `json:"readAt"`
	ClientID    string     `json:"clientId,omitempty"`
}

type SendRequest struct {
	Body     string `json:"body" binding:"required,max=4000"`
	ClientID string `json:"clientId" binding:"max=64"`
}

type MessagesPage struct {
	Messages []Message `json:"messages"`
	HasMore  bool      `json:"hasMore"`
}

type ReadReceipt struct {
	MatchID  string    `json:"matchId"`
	ReaderID string    `json:"readerId"`
	ReadAt   time.Time `json:"readAt"`
	Count    int64     `json:"count"`
}
