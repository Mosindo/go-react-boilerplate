package chat

import (
	"context"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/platform/realtime"
)

var (
	ErrNoAccess       = errors.New("conversation not found")
	ErrEmptyMessage   = errors.New("message cannot be empty")
	ErrMessageTooLong = errors.New("message is too long (2000 characters max)")
	ErrInvalidCursor  = errors.New("invalid cursor")
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

// NormalizeMessage trims a message and strips control characters (except
// newlines/tabs) while enforcing the size limit.
func NormalizeMessage(content string) (string, error) {
	cleaned := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, content)
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return "", ErrEmptyMessage
	}
	if utf8.RuneCountInString(cleaned) > MaxMessageRunes {
		return "", ErrMessageTooLong
	}
	return cleaned, nil
}

func (s *Service) access(ctx context.Context, conversationID, userID string) (access, error) {
	a, err := s.repo.Access(ctx, conversationID, userID)
	if errors.Is(err, ErrRepoNoAccess) {
		return access{}, ErrNoAccess
	}
	return a, err
}

func (s *Service) Messages(ctx context.Context, conversationID, userID, beforeID string, limit int) (MessagesResponse, error) {
	a, err := s.access(ctx, conversationID, userID)
	if err != nil {
		return MessagesResponse{}, err
	}
	msgs, err := s.repo.ListMessages(ctx, conversationID, beforeID, limit+1)
	if err != nil {
		if errors.Is(err, ErrRepoCursorInvalid) {
			return MessagesResponse{}, ErrInvalidCursor
		}
		return MessagesResponse{}, err
	}
	hasMore := len(msgs) > limit
	if hasMore {
		msgs = msgs[1:]
	}
	readAt, err := s.repo.OtherLastReadAt(ctx, conversationID, a.OtherUserID)
	if err != nil {
		return MessagesResponse{}, err
	}
	return MessagesResponse{Messages: msgs, HasMore: hasMore, OtherLastReadAt: readAt}, nil
}

func (s *Service) Send(ctx context.Context, conversationID, userID, content string) (Message, error) {
	normalized, err := NormalizeMessage(content)
	if err != nil {
		return Message{}, err
	}
	a, err := s.access(ctx, conversationID, userID)
	if err != nil {
		return Message{}, err
	}
	msg, err := s.repo.CreateMessage(ctx, conversationID, userID, a.OtherUserID, normalized)
	if err != nil {
		return Message{}, err
	}
	if s.publisher != nil {
		s.publisher.Publish(a.OtherUserID, "message.created", msg)
		s.publisher.Publish(userID, "message.created", msg)
	}
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, conversationID, userID string) (ReadEvent, error) {
	a, err := s.access(ctx, conversationID, userID)
	if err != nil {
		return ReadEvent{}, err
	}
	at, err := s.repo.MarkRead(ctx, conversationID, userID)
	if err != nil {
		return ReadEvent{}, err
	}
	ev := ReadEvent{ConversationID: conversationID, UserID: userID, ReadAt: at}
	if s.publisher != nil {
		s.publisher.Publish(a.OtherUserID, "conversation.read", ev)
		s.publisher.Publish(userID, "conversation.read", ev)
	}
	return ev, nil
}
