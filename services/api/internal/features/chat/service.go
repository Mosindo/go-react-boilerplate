package chat

import (
	"context"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrEmptyMessage   = errors.New("message is empty")
	ErrMessageTooLong = errors.New("message too long")
)

type Service struct {
	repo      Repository
	profiles  *profiles.Service
	publisher realtime.Publisher
}

func NewService(repo Repository, profileService *profiles.Service, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, profiles: profileService, publisher: publisher}
}

func (s *Service) List(ctx context.Context, userID string, limit, offset int) (ConversationsResponse, error) {
	rows, err := s.repo.List(ctx, userID, limit+1, offset, "")
	if err != nil {
		return ConversationsResponse{}, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	items, err := s.decorate(ctx, userID, rows)
	if err != nil {
		return ConversationsResponse{}, err
	}
	return ConversationsResponse{Conversations: items, HasMore: hasMore}, nil
}

func (s *Service) Get(ctx context.Context, userID, conversationID string) (Conversation, error) {
	rows, err := s.repo.List(ctx, userID, 1, 0, conversationID)
	if err != nil {
		return Conversation{}, err
	}
	items, err := s.decorate(ctx, userID, rows)
	if err != nil {
		return Conversation{}, err
	}
	if len(items) == 0 {
		return Conversation{}, ErrNotParticipant
	}
	return items[0], nil
}

func (s *Service) decorate(ctx context.Context, userID string, rows []conversationRow) ([]Conversation, error) {
	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = row.OtherUserID
	}
	cards, err := s.profiles.Cards(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]profiles.Card, len(cards))
	for _, card := range cards {
		byID[card.UserID] = card
	}
	out := make([]Conversation, 0, len(rows))
	for _, row := range rows {
		card, ok := byID[row.OtherUserID]
		if !ok {
			continue
		}
		out = append(out, Conversation{
			ID:              row.ID,
			MatchID:         row.MatchID,
			MatchedAt:       row.MatchedAt,
			Profile:         card,
			LastMessage:     row.LastMessage,
			UnreadCount:     row.UnreadCount,
			OtherLastReadAt: row.OtherLastReadAt,
		})
	}
	return out, nil
}

func (s *Service) Messages(ctx context.Context, userID, conversationID, beforeID string, limit int) (MessagesResponse, error) {
	messages, otherLastRead, err := s.repo.Messages(ctx, userID, conversationID, beforeID, limit+1)
	if err != nil {
		return MessagesResponse{}, err
	}
	hasMore := len(messages) > limit
	if hasMore {
		messages = messages[:limit]
	}
	return MessagesResponse{Messages: messages, HasMore: hasMore, OtherLastReadAt: otherLastRead}, nil
}

// NormalizeBody trims, strips control characters and enforces the length limit.
func NormalizeBody(body string) (string, error) {
	cleaned := strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, body))
	if cleaned == "" {
		return "", ErrEmptyMessage
	}
	if utf8.RuneCountInString(cleaned) > MaxMessageRunes {
		return "", ErrMessageTooLong
	}
	return cleaned, nil
}

func (s *Service) Send(ctx context.Context, userID, conversationID, body string) (Message, error) {
	cleaned, err := NormalizeBody(body)
	if err != nil {
		return Message{}, err
	}
	message, otherID, err := s.repo.Send(ctx, userID, conversationID, cleaned)
	if err != nil {
		return Message{}, err
	}
	event := realtime.Event{Type: "message.new", Data: message}
	s.publisher.Publish(otherID, event)
	s.publisher.Publish(userID, event)
	return message, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, conversationID string) (ReadEvent, error) {
	readAt, otherID, err := s.repo.MarkRead(ctx, userID, conversationID)
	if err != nil {
		return ReadEvent{}, err
	}
	event := ReadEvent{ConversationID: conversationID, UserID: userID, ReadAt: readAt}
	s.publisher.Publish(otherID, realtime.Event{Type: "conversation.read", Data: event})
	return event, nil
}

func (s *Service) Hide(ctx context.Context, userID, conversationID string) error {
	return s.repo.Hide(ctx, userID, conversationID)
}
