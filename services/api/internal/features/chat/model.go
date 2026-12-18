package chat

import "time"

const (
	MaxMessageRunes          = 2000
	DefaultConversationLimit = 30
	MaxConversationLimit     = 100
	DefaultMessagesLimit     = 50
	MaxMessagesLimit         = 100
)

type ChatUser struct {
	UserID    string  `json:"userId"`
	FirstName string  `json:"firstName"`
	PhotoURL  *string `json:"photoUrl"`
}

type LastMessage struct {
	ID           string    `json:"id"`
	SenderUserID string    `json:"senderUserId"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"createdAt"`
}

type Conversation struct {
	MatchID     string       `json:"matchId"`
	User        ChatUser     `json:"user"`
	MatchedAt   time.Time    `json:"matchedAt"`
	LastMessage *LastMessage `json:"lastMessage"`
	UnreadCount int          `json:"unreadCount"`
}

type ConversationsResponse struct {
	Chats       []Conversation `json:"chats"`
	TotalUnread int            `json:"totalUnread"`
}

type Message struct {
	ID           string    `json:"id"`
	SenderUserID string    `json:"senderUserId"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"createdAt"`
}

type MessagesResponse struct {
	Messages        []Message  `json:"messages"`
	HasMore         bool       `json:"hasMore"`
	OtherLastReadAt *time.Time `json:"otherLastReadAt"`
}

type SendMessageRequest struct {
	Content string `json:"content" binding:"required,max=8000"`
}

type ReadResponse struct {
	ReadAt time.Time `json:"readAt"`
}

type storedConversation struct {
	Conversation
	PrimaryPhotoID *string
}
