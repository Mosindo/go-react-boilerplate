package chat

import (
	"context"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/platform/realtime"
)

// Notifier is implemented by notifications.Service.
type Notifier interface {
	Notify(ctx context.Context, userID, typ, title, body string, data map[string]string)
}

// NameLookup returns a member's first name (for notification texts).
type NameLookup interface {
	FirstName(ctx context.Context, userID string) (string, error)
}

type Service struct {
	repo      Repository
	notifier  Notifier
	names     NameLookup
	publisher realtime.Publisher
}

func NewService(repo Repository, notifier Notifier, names NameLookup, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, notifier: notifier, names: names, publisher: publisher}
}

// NormalizeBody trims the message, strips control characters (except line
// breaks) and enforces the length limit.
func NormalizeBody(raw string) (string, error) {
	var b strings.Builder
	for _, r := range raw {
		if r == '\n' || !unicode.IsControl(r) {
			b.WriteRune(r)
		}
	}
	body := strings.TrimSpace(b.String())
	if body == "" {
		return "", ErrEmptyMessage
	}
	if utf8.RuneCountInString(body) > MaxMessageRunes {
		return "", ErrMessageTooLong
	}
	return body, nil
}

func (s *Service) List(ctx context.Context, userID, matchID, beforeID string, limit int) (MessagesResponse, error) {
	m, err := s.repo.Membership(ctx, userID, matchID)
	if err != nil {
		return MessagesResponse{}, err
	}
	items, err := s.repo.ListMessages(ctx, matchID, m.HiddenAt, beforeID, limit+1)
	if err != nil {
		return MessagesResponse{}, err
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	if items == nil {
		items = []Message{}
	}
	return MessagesResponse{Messages: items, HasMore: hasMore, OtherLastReadAt: m.OtherLastReadAt}, nil
}

func (s *Service) Send(ctx context.Context, userID, matchID, rawBody string) (Message, error) {
	body, err := NormalizeBody(rawBody)
	if err != nil {
		return Message{}, err
	}
	m, err := s.repo.Membership(ctx, userID, matchID)
	if err != nil {
		return Message{}, err
	}
	msg, firstUnread, err := s.repo.CreateMessage(ctx, matchID, userID, body)
	if err != nil {
		return Message{}, err
	}
	ev := realtime.Event{Type: realtime.EventMessageCreated, Data: msg}
	s.publisher.Publish(m.OtherUserID, ev)
	s.publisher.Publish(userID, ev) // other devices of the sender
	if firstUnread {
		name, err := s.names.FirstName(ctx, userID)
		if err != nil {
			name = "Votre match"
		}
		s.notifier.Notify(ctx, m.OtherUserID, "message", fmt.Sprintf("Nouveau message de %s", name), preview(body),
			map[string]string{"matchId": matchID, "userId": userID})
	}
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, matchID string) error {
	m, err := s.repo.Membership(ctx, userID, matchID)
	if err != nil {
		return err
	}
	readAt, err := s.repo.MarkRead(ctx, userID, matchID)
	if err != nil {
		return err
	}
	s.publisher.Publish(m.OtherUserID, realtime.Event{
		Type: realtime.EventMatchRead,
		Data: map[string]any{"matchId": matchID, "userId": userID, "readAt": readAt},
	})
	return nil
}

// Hide removes the conversation from the caller's list and history only.
// It reappears (with new messages only) if the other person writes again.
func (s *Service) Hide(ctx context.Context, userID, matchID string) error {
	return s.repo.Hide(ctx, userID, matchID)
}

func preview(body string) string {
	const max = 80
	flat := strings.Join(strings.Fields(body), " ")
	if utf8.RuneCountInString(flat) <= max {
		return flat
	}
	r := []rune(flat)
	return string(r[:max]) + "…"
}
