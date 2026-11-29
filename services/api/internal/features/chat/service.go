package chat

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/platform/realtime"
)

var (
	ErrEmptyMessage   = errors.New("message cannot be empty")
	ErrMessageTooLong = errors.New("message is too long (2000 characters max)")
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
	now       func() time.Time
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher, now: time.Now}
}

// NormalizeMessage strips control characters (keeping newlines and tabs) and
// enforces length limits.
func NormalizeMessage(raw string) (string, error) {
	cleaned := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) || r == 0xFEFF {
			return -1
		}
		return r
	}, raw)
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return "", ErrEmptyMessage
	}
	if utf8.RuneCountInString(cleaned) > MaxMessageRunes {
		return "", ErrMessageTooLong
	}
	return cleaned, nil
}

func (s *Service) Messages(ctx context.Context, userID, conversationID string, before *time.Time, limit int) (MessagesResponse, error) {
	access, err := s.repo.Access(ctx, conversationID, userID)
	if err != nil {
		return MessagesResponse{}, err
	}
	// Fetch one extra row to know whether older messages exist.
	items, err := s.repo.ListMessages(ctx, conversationID, before, limit+1)
	if err != nil {
		return MessagesResponse{}, err
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[1:]
	}
	return MessagesResponse{Messages: items, HasMore: hasMore, PeerLastReadAt: access.PeerLastReadAt}, nil
}

func (s *Service) Send(ctx context.Context, userID, conversationID, content string) (Message, error) {
	normalized, err := NormalizeMessage(content)
	if err != nil {
		return Message{}, err
	}
	access, err := s.repo.Access(ctx, conversationID, userID)
	if err != nil {
		return Message{}, err
	}
	msg, err := s.repo.CreateMessage(ctx, access, userID, normalized)
	if err != nil {
		return Message{}, err
	}
	event := realtime.Event{Type: realtime.EventMessageCreated, Data: msg}
	s.publisher.Publish(access.PeerID, event)
	s.publisher.Publish(userID, event) // other devices of the sender
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, conversationID string) (ReadEvent, error) {
	access, err := s.repo.Access(ctx, conversationID, userID)
	if err != nil {
		return ReadEvent{}, err
	}
	readAt, err := s.repo.MarkRead(ctx, conversationID, userID, s.now())
	if err != nil {
		return ReadEvent{}, err
	}
	ev := ReadEvent{ConversationID: conversationID, ReaderID: userID, ReadAt: readAt}
	s.publisher.Publish(access.PeerID, realtime.Event{Type: realtime.EventConversationRead, Data: ev})
	s.publisher.Publish(userID, realtime.Event{Type: realtime.EventConversationRead, Data: ev})
	return ev, nil
}
