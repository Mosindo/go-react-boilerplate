package chat

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrEmptyMessage     = errors.New("message content required")
	ErrMessageTooLong   = errors.New("message must be 2000 characters or fewer")
	ErrSelfConversation = errors.New("you cannot message yourself")
)

type Service struct {
	repo      Repository
	signer    *media.Signer
	publisher realtime.Publisher
	now       func() time.Time
}

func NewService(repo Repository, signer *media.Signer, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, signer: signer, publisher: publisher, now: time.Now}
}

func (s *Service) ListConversations(ctx context.Context, userID string, limit, offset int) (ConversationsResponse, error) {
	if limit <= 0 || limit > MaxConversationLimit {
		limit = DefaultConversationLimit
	}
	if offset < 0 {
		offset = 0
	}
	stored, err := s.repo.ListConversations(ctx, userID, limit, offset)
	if err != nil {
		return ConversationsResponse{}, err
	}
	total, err := s.repo.TotalUnread(ctx, userID)
	if err != nil {
		return ConversationsResponse{}, err
	}
	now := s.now()
	out := make([]Conversation, 0, len(stored))
	for _, c := range stored {
		conv := c.Conversation
		if c.PrimaryPhotoID != nil {
			url := s.signer.PhotoURL(*c.PrimaryPhotoID, now)
			conv.User.PhotoURL = &url
		}
		out = append(out, conv)
	}
	return ConversationsResponse{Chats: out, TotalUnread: total}, nil
}

func (s *Service) ListMessages(ctx context.Context, userID, otherID string, before *time.Time, limit int) (MessagesResponse, error) {
	if userID == otherID {
		return MessagesResponse{}, ErrSelfConversation
	}
	if limit <= 0 || limit > MaxMessagesLimit {
		limit = DefaultMessagesLimit
	}
	conversationID, err := s.repo.ConversationID(ctx, userID, otherID)
	if err != nil {
		return MessagesResponse{}, err
	}
	items, err := s.repo.ListMessages(ctx, conversationID, userID, before, limit+1)
	if err != nil {
		return MessagesResponse{}, err
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	// Repository returns newest first; clients render oldest first.
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}
	otherRead, err := s.repo.LastReadAt(ctx, conversationID, otherID)
	if err != nil {
		return MessagesResponse{}, err
	}
	return MessagesResponse{Messages: items, HasMore: hasMore, OtherLastReadAt: otherRead}, nil
}

func (s *Service) Send(ctx context.Context, senderID, recipientID, content string) (Message, error) {
	if senderID == recipientID {
		return Message{}, ErrSelfConversation
	}
	normalized, err := normalizeContent(content)
	if err != nil {
		return Message{}, err
	}
	conversationID, err := s.repo.ConversationID(ctx, senderID, recipientID)
	if err != nil {
		return Message{}, err
	}
	msg, err := s.repo.CreateMessage(ctx, conversationID, senderID, recipientID, normalized)
	if err != nil {
		return Message{}, err
	}
	if s.publisher != nil {
		s.publisher.Publish(recipientID, realtime.Event{Type: "message.created", Data: map[string]any{"userId": senderID, "message": msg}})
		s.publisher.Publish(senderID, realtime.Event{Type: "message.created", Data: map[string]any{"userId": recipientID, "message": msg}})
	}
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, otherID string) (time.Time, error) {
	conversationID, err := s.repo.ConversationID(ctx, userID, otherID)
	if err != nil {
		return time.Time{}, err
	}
	readAt, err := s.repo.MarkRead(ctx, conversationID, userID)
	if err != nil {
		return time.Time{}, err
	}
	if s.publisher != nil {
		s.publisher.Publish(otherID, realtime.Event{Type: "message.read", Data: map[string]any{"userId": userID, "readAt": readAt}})
	}
	return readAt, nil
}

// Clear hides the current history for the caller only ("delete for me").
func (s *Service) Clear(ctx context.Context, userID, otherID string) error {
	conversationID, err := s.repo.ConversationID(ctx, userID, otherID)
	if err != nil {
		return err
	}
	return s.repo.Clear(ctx, conversationID, userID)
}

func normalizeContent(content string) (string, error) {
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, strings.TrimSpace(content))
	if cleaned == "" {
		return "", ErrEmptyMessage
	}
	if utf8.RuneCountInString(cleaned) > MaxMessageRunes {
		return "", ErrMessageTooLong
	}
	return cleaned, nil
}
