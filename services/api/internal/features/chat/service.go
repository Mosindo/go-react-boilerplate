package chat

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrConversationNotFound = httpx.NotFound("conversation_not_found", "conversation not found")
	ErrEmptyMessage         = httpx.BadRequest("empty_message", "message cannot be empty")
	ErrMessageTooLong       = httpx.BadRequest("message_too_long", "messages are limited to 2000 characters")
	ErrInvalidCursor        = httpx.BadRequest("invalid_cursor", "invalid before cursor")
)

type ProfileCards interface {
	PublicCards(ctx context.Context, viewerID string, userIDs []string) (map[string]profiles.PublicProfileResponse, error)
}

type Presence interface {
	IsOnline(userID string) bool
}

type Service struct {
	repo      Repository
	cards     ProfileCards
	notifier  notifications.Notifier
	publisher realtime.Publisher
	presence  Presence
}

func NewService(repo Repository, cards ProfileCards, notifier notifications.Notifier, publisher realtime.Publisher, presence Presence) *Service {
	return &Service{repo: repo, cards: cards, notifier: notifier, publisher: publisher, presence: presence}
}

func (s *Service) ListConversations(ctx context.Context, userID string, limit, offset int) (ConversationsResponse, error) {
	rows, err := s.repo.ListConversations(ctx, userID, limit+1, offset)
	if err != nil {
		return ConversationsResponse{}, err
	}
	var next *int
	if len(rows) > limit {
		rows = rows[:limit]
		n := offset + limit
		next = &n
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.OtherUserID
	}
	cards, err := s.cards.PublicCards(ctx, userID, ids)
	if err != nil {
		return ConversationsResponse{}, err
	}
	out := make([]Conversation, 0, len(rows))
	for _, r := range rows {
		card, ok := cards[r.OtherUserID]
		if !ok {
			continue
		}
		var photo *string
		if len(card.Photos) > 0 {
			photo = &card.Photos[0].URL
		}
		out = append(out, Conversation{
			MatchID:     r.MatchID,
			MatchedAt:   r.MatchedAt,
			User:        ConversationUser{UserID: card.UserID, FirstName: card.FirstName, Age: card.Age, PhotoURL: photo},
			LastMessage: r.LastMessage,
			UnreadCount: r.UnreadCount,
		})
	}
	return ConversationsResponse{Conversations: out, NextOffset: next}, nil
}

func (s *Service) ListMessages(ctx context.Context, userID, matchID, beforeID string, limit int) (MessagesResponse, error) {
	beforeID = strings.ToLower(strings.TrimSpace(beforeID))
	if beforeID != "" && !httpx.IsUUID(beforeID) {
		return MessagesResponse{}, ErrInvalidCursor
	}
	member, err := s.membership(ctx, matchID, userID)
	if err != nil {
		return MessagesResponse{}, err
	}
	msgs, err := s.repo.ListMessages(ctx, matchID, userID, beforeID, limit+1, member.OtherReadReceipts)
	if err != nil {
		return MessagesResponse{}, err
	}
	hasMore := len(msgs) > limit
	if hasMore {
		msgs = msgs[1:]
	}
	return MessagesResponse{Messages: msgs, HasMore: hasMore}, nil
}

func (s *Service) Send(ctx context.Context, userID, matchID, rawBody string) (Message, error) {
	body, err := NormalizeMessage(rawBody)
	if err != nil {
		return Message{}, err
	}
	member, err := s.membership(ctx, matchID, userID)
	if err != nil {
		return Message{}, err
	}
	msg, unreadStreak, err := s.repo.InsertMessage(ctx, matchID, userID, body)
	if err != nil {
		return Message{}, err
	}

	s.publisher.Publish(member.OtherUserID, "message.created", msg)
	s.publisher.Publish(userID, "message.created", msg)

	// Offline members get one in-app notification per unread streak instead of one per message.
	if unreadStreak == 1 && !s.presence.IsOnline(member.OtherUserID) {
		cards, err := s.cards.PublicCards(ctx, member.OtherUserID, []string{userID})
		if err == nil {
			name := cards[userID].FirstName
			if err := s.notifier.Notify(ctx, member.OtherUserID, notifications.TypeMessage, "Nouveau message",
				name+" vous a écrit.", map[string]string{"matchId": matchID, "userId": userID}); err != nil {
				log.Printf(`{"event":"notify_failed","type":"message","error":%q}`, err.Error())
			}
		}
	}
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, matchID string) error {
	member, err := s.membership(ctx, matchID, userID)
	if err != nil {
		return err
	}
	updated, err := s.repo.MarkRead(ctx, matchID, userID)
	if err != nil {
		return err
	}
	if updated > 0 && member.OwnReadReceipts {
		s.publisher.Publish(member.OtherUserID, "message.read", ReadEvent{MatchID: matchID, ReadAt: time.Now().UTC()})
	}
	return nil
}

func (s *Service) membership(ctx context.Context, matchID, userID string) (membership, error) {
	m, err := s.repo.Membership(ctx, matchID, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return membership{}, ErrConversationNotFound
		}
		return membership{}, err
	}
	return m, nil
}

// NormalizeMessage trims the text, strips control characters (except new lines) and enforces limits.
func NormalizeMessage(raw string) (string, error) {
	cleaned := strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if unicode.IsControl(r) {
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
