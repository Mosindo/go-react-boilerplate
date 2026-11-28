package chat

import "time"

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	SenderID       string    `json:"senderId"`
	Body           string    `json:"body"`
	ClientID       *string   `json:"clientId"`
	CreatedAt      time.Time `json:"createdAt"`
}

// Membership is the caller's relation to a conversation.
type Membership struct {
	ConversationID  string
	MatchID         string
	OtherUserID     string
	OtherFirstName  string
	OtherLastReadAt *time.Time
}

type SendMessageRequest struct {
	Body     string `json:"body" binding:"required,max=8000"`
	ClientID string `json:"clientId" binding:"omitempty,uuid"`
}

type MessagesResponse struct {
	Messages        []Message  `json:"messages"`
	NextCursor      *string    `json:"nextCursor"`
	OtherLastReadAt *time.Time `json:"otherLastReadAt"`
	MatchID         string     `json:"matchId"`
	OtherUserID     string     `json:"otherUserId"`
}

type ReadResponse struct {
	LastReadAt time.Time `json:"lastReadAt"`
}
