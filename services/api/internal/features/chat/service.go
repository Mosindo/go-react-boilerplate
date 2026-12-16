package chat

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/platform/realtime"
)

var ErrInvalidMessage = errors.New("message must contain 1 to 1000 characters")

type Notifier interface {
	Notify(ctx context.Context, userID, kind, title, body string, data map[string]string)
	MarkConversationRead(ctx context.Context, userID, matchID string)
}

type NameLookup interface {
	FirstName(ctx context.Context, userID string) string
}

type Service struct {
	repo      Repository
	notifier  Notifier
	publisher realtime.Publisher
	names     NameLookup
	now       func() time.Time
}

func NewService(repo Repository, notifier Notifier, publisher realtime.Publisher, names NameLookup) *Service {
	return &Service{repo: repo, notifier: notifier, publisher: publisher, names: names, now: time.Now}
}

// NormalizeMessage trims the body, removes control characters (keeping line
// breaks) and enforces the length limit.
func NormalizeMessage(raw string) (string, error) {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if r == '\n' || !unicode.IsControl(r) {
			b.WriteRune(r)
		}
	}
	body := strings.TrimSpace(b.String())
	n := utf8.RuneCountInString(body)
	if n == 0 || n > MaxMessageRunes {
		return "", ErrInvalidMessage
	}
	return body, nil
}

func (s *Service) List(ctx context.Context, userID, matchID, beforeID string, limit int) (MessagesPage, error) {
	if _, err := s.repo.PartnerID(ctx, userID, matchID); err != nil {
		return MessagesPage{}, err
	}
	messages, err := s.repo.ListMessages(ctx, matchID, beforeID, limit+1)
	if err != nil {
		return MessagesPage{}, err
	}
	page := MessagesPage{Messages: messages, HasMore: len(messages) > limit}
	if page.HasMore {
		page.Messages = messages[:limit]
	}
	return page, nil
}

func (s *Service) Send(ctx context.Context, userID, matchID, rawBody, clientID string) (Message, error) {
	body, err := NormalizeMessage(rawBody)
	if err != nil {
		return Message{}, err
	}
	partnerID, err := s.repo.PartnerID(ctx, userID, matchID)
	if err != nil {
		return Message{}, err
	}
	msg, err := s.repo.CreateMessage(ctx, matchID, userID, partnerID, body)
	if err != nil {
		return Message{}, err
	}
	msg.ClientID = clientID

	s.publisher.Publish(ctx, []string{partnerID, userID}, realtime.Event{Type: "message.created", Data: msg})
	preview := body
	if utf8.RuneCountInString(preview) > 120 {
		preview = string([]rune(preview)[:120]) + "…"
	}
	s.notifier.Notify(ctx, partnerID, notifications.TypeMessage, "Nouveau message de "+s.names.FirstName(ctx, userID), preview, map[string]string{"matchId": matchID})
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, matchID string) (ReadReceipt, error) {
	partnerID, err := s.repo.PartnerID(ctx, userID, matchID)
	if err != nil {
		return ReadReceipt{}, err
	}
	now := s.now().UTC()
	count, err := s.repo.MarkRead(ctx, matchID, userID, now)
	if err != nil {
		return ReadReceipt{}, err
	}
	receipt := ReadReceipt{MatchID: matchID, ReaderID: userID, ReadAt: now, Count: count}
	if count > 0 {
		s.publisher.Publish(ctx, []string{partnerID, userID}, realtime.Event{Type: "messages.read", Data: receipt})
	}
	s.notifier.MarkConversationRead(ctx, userID, matchID)
	return receipt, nil
}
