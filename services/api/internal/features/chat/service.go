package chat

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrEmptyMessage   = errors.New("message cannot be empty")
	ErrMessageTooLong = errors.New("message must be at most 2000 characters")
)

type Notifier interface {
	Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) error
	MarkConversationRead(ctx context.Context, userID, conversationID string) error
}

type Publisher interface {
	Publish(userID string, event realtime.Event)
	IsOnline(userID string) bool
}

type Service struct {
	repo     Repository
	notifier Notifier
	pub      Publisher
}

func NewService(repo Repository, notifier Notifier, pub Publisher) *Service {
	return &Service{repo: repo, notifier: notifier, pub: pub}
}

func (s *Service) List(ctx context.Context, userID string, limit, offset int) ([]Conversation, error) {
	return s.repo.List(ctx, userID, limit, offset)
}

func (s *Service) Messages(ctx context.Context, userID, conversationID, beforeID string, limit int) (MessagePage, error) {
	access, err := s.repo.Access(ctx, userID, conversationID)
	if err != nil {
		return MessagePage{}, err
	}
	// Fetch one extra row to know whether older messages exist.
	rows, err := s.repo.Messages(ctx, conversationID, access.ClearedAt, beforeID, limit+1)
	if err != nil {
		return MessagePage{}, err
	}
	page := MessagePage{PeerLastReadAt: access.PeerLastReadAt}
	if len(rows) > limit {
		page.HasMore = true
		rows = rows[:limit]
	}
	// Return chronological order for display.
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	page.Messages = rows
	return page, nil
}

func (s *Service) Send(ctx context.Context, userID, conversationID, content, senderName string) (Message, error) {
	content, err := NormalizeContent(content)
	if err != nil {
		return Message{}, err
	}
	access, err := s.repo.Access(ctx, userID, conversationID)
	if err != nil {
		return Message{}, err
	}
	msg, err := s.repo.Create(ctx, conversationID, userID, content)
	if err != nil {
		return Message{}, err
	}

	event := realtime.Event{"type": "message", "conversationId": conversationID, "message": toResponse(msg)}
	s.pub.Publish(access.PeerUserID, event)
	s.pub.Publish(userID, event) // the sender's other devices

	title := "Nouveau message"
	if senderName != "" {
		title = senderName
	}
	if err := s.notifier.Notify(ctx, access.PeerUserID, notifications.TypeMessage, title, Preview(content),
		map[string]string{"conversationId": conversationID, "matchId": access.MatchID, "userId": userID}); err != nil {
		log.Printf(`{"event":"message_notify_failed","error":%q}`, err.Error())
	}
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, conversationID string) (time.Time, error) {
	access, err := s.repo.Access(ctx, userID, conversationID)
	if err != nil {
		return time.Time{}, err
	}
	at, err := s.repo.MarkRead(ctx, userID, conversationID)
	if err != nil {
		return time.Time{}, err
	}
	if err := s.notifier.MarkConversationRead(ctx, userID, conversationID); err != nil {
		log.Printf(`{"event":"notification_mark_read_failed","error":%q}`, err.Error())
	}
	s.pub.Publish(access.PeerUserID, realtime.Event{"type": "read", "conversationId": conversationID, "userId": userID, "lastReadAt": at})
	return at, nil
}

// Clear hides the history for the caller only; the peer keeps theirs.
func (s *Service) Clear(ctx context.Context, userID, conversationID string) error {
	if _, err := s.repo.Access(ctx, userID, conversationID); err != nil {
		return err
	}
	return s.repo.Clear(ctx, userID, conversationID)
}

// NormalizeContent trims and validates a message body.
func NormalizeContent(content string) (string, error) {
	content = strings.TrimSpace(strings.ReplaceAll(content, "\r\n", "\n"))
	if content == "" {
		return "", ErrEmptyMessage
	}
	if !utf8.ValidString(content) {
		return "", ErrEmptyMessage
	}
	if utf8.RuneCountInString(content) > MaxMessageRunes {
		return "", ErrMessageTooLong
	}
	return content, nil
}

// Preview shortens a message for notifications.
func Preview(content string) string {
	content = strings.Join(strings.Fields(content), " ")
	if utf8.RuneCountInString(content) <= 80 {
		return content
	}
	return string([]rune(content)[:77]) + "..."
}

func toResponse(m Message) MessageResponse {
	return MessageResponse(m)
}
