package chat

import "time"

const MaxMessageRunes = 2000

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	SenderUserID   string    `json:"senderUserId"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"createdAt"`
}

type MessagesResponse struct {
	Messages []Message `json:"messages"`
	HasMore  bool      `json:"hasMore"`
	// OtherLastReadAt lets the client show read receipts.
	OtherLastReadAt *time.Time `json:"otherLastReadAt,omitempty"`
}

type SendMessageRequest struct {
	Content string `json:"content" binding:"required,max=8000"`
}

type ReadEvent struct {
	ConversationID string    `json:"conversationId"`
	UserID         string    `json:"userId"`
	ReadAt         time.Time `json:"readAt"`
}

// access describes the caller's right to a conversation.
type access struct {
	OtherUserID string
}
