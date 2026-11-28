package chat

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
)

var ErrInvalidMessage = errors.New("message must contain between 1 and 2000 characters")

const (
	maxMessageRunes      = 2000
	defaultMessagesLimit = 30
	maxMessagesLimit     = 100
)

// Notifier records an inbox notification for a new message.
type Notifier interface {
	NotifyMessage(ctx context.Context, userID, senderID, conversationID, preview string) error
}

type Publisher interface {
	Publish(userID string, eventType string, data any)
}

type Service struct {
	repo      Repository
	notifier  Notifier
	publisher Publisher
}

func NewService(repo Repository, notifier Notifier, publisher Publisher) *Service {
	return &Service{repo: repo, notifier: notifier, publisher: publisher}
}

func (s *Service) ListMessages(ctx context.Context, userID, conversationID, rawCursor string, limit int) (MessagesResponse, error) {
	cursor, err := httpx.DecodeCursor(rawCursor)
	if err != nil {
		return MessagesResponse{}, err
	}
	m, err := s.repo.GetMembership(ctx, conversationID, userID)
	if err != nil {
		return MessagesResponse{}, err
	}
	if limit <= 0 || limit > maxMessagesLimit {
		limit = defaultMessagesLimit
	}
	messages, err := s.repo.ListMessages(ctx, conversationID, cursor, limit+1)
	if err != nil {
		return MessagesResponse{}, err
	}
	resp := MessagesResponse{OtherLastReadAt: m.OtherLastReadAt, MatchID: m.MatchID, OtherUserID: m.OtherUserID}
	if len(messages) > limit {
		messages = messages[:limit]
		last := messages[len(messages)-1]
		next := httpx.EncodeCursor(last.CreatedAt, last.ID)
		resp.NextCursor = &next
	}
	resp.Messages = messages
	return resp, nil
}

// NormalizeMessage trims and validates a message body.
func NormalizeMessage(body string) (string, error) {
	cleaned, ok := profiles.CleanText(body, maxMessageRunes, true)
	if !ok || strings.TrimSpace(cleaned) == "" {
		return "", ErrInvalidMessage
	}
	return cleaned, nil
}

func (s *Service) Send(ctx context.Context, userID, conversationID, body, clientID string) (Message, error) {
	cleaned, err := NormalizeMessage(body)
	if err != nil {
		return Message{}, err
	}
	m, err := s.repo.GetMembership(ctx, conversationID, userID)
	if err != nil {
		return Message{}, err
	}
	var client *string
	if clientID != "" {
		lowered := strings.ToLower(clientID)
		client = &lowered
	}
	msg, created, err := s.repo.CreateMessage(ctx, conversationID, userID, cleaned, client)
	if err != nil {
		return Message{}, err
	}
	if !created {
		return msg, nil
	}
	if s.publisher != nil {
		s.publisher.Publish(m.OtherUserID, "message.created", msg)
		s.publisher.Publish(userID, "message.created", msg)
	}
	if s.notifier != nil {
		if err := s.notifier.NotifyMessage(ctx, m.OtherUserID, userID, conversationID, cleaned); err != nil {
			log.Printf(`{"event":"notify_message_error","error":%q}`, err.Error())
		}
	}
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, conversationID string) (time.Time, error) {
	m, err := s.repo.GetMembership(ctx, conversationID, userID)
	if err != nil {
		return time.Time{}, err
	}
	readAt, err := s.repo.MarkRead(ctx, conversationID, userID)
	if err != nil {
		return time.Time{}, err
	}
	if s.publisher != nil {
		payload := map[string]any{"conversationId": conversationID, "readerId": userID, "lastReadAt": readAt}
		s.publisher.Publish(m.OtherUserID, "conversation.read", payload)
		s.publisher.Publish(userID, "conversation.read", payload)
	}
	return readAt, nil
}

// Hide removes the conversation from the caller's list only (the other
// participant keeps it). It reappears if a new message arrives.
func (s *Service) Hide(ctx context.Context, userID, conversationID string) error {
	if _, err := s.repo.GetMembership(ctx, conversationID, userID); err != nil {
		return err
	}
	return s.repo.Hide(ctx, conversationID, userID)
}
