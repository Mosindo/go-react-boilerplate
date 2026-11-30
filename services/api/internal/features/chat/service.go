package chat

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/realtime"
)

const maxMessageRunes = 2000

var (
	// Non-members get a 404 so the existence of a conversation never leaks.
	ErrConversationNotFound = apperr.NotFound("conversation_not_found", "conversation not found")
	ErrInvalidMessage       = apperr.Invalid("invalid_message", "message must contain 1 to 2000 characters")
)

type Service struct {
	repo     Repository
	profiles *profiles.Service
	pub      realtime.Publisher
}

func NewService(repo Repository, profileSvc *profiles.Service, pub realtime.Publisher) *Service {
	return &Service{repo: repo, profiles: profileSvc, pub: pub}
}

// NormalizeMessage trims the body and rejects empty, oversized or
// control-character content (newlines and tabs are allowed).
func NormalizeMessage(body string) (string, error) {
	body = strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n"))
	if body == "" || utf8.RuneCountInString(body) > maxMessageRunes {
		return "", ErrInvalidMessage
	}
	for _, r := range body {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return "", ErrInvalidMessage
		}
	}
	return body, nil
}

func (s *Service) member(ctx context.Context, matchID, userID string) (membership, error) {
	m, err := s.repo.Membership(ctx, matchID, userID)
	if errors.Is(err, errRepoNotMember) {
		return m, ErrConversationNotFound
	}
	return m, err
}

func (s *Service) hydrate(ctx context.Context, userID string, rows []conversationRow) ([]Conversation, error) {
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.OtherUserID
	}
	list, err := s.profiles.PublicProfiles(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]profiles.PublicProfile, len(list))
	for _, p := range list {
		byID[p.UserID] = p
	}
	out := make([]Conversation, 0, len(rows))
	for _, r := range rows {
		p, ok := byID[r.OtherUserID]
		if !ok {
			continue
		}
		out = append(out, Conversation{
			MatchID:         r.MatchID,
			MatchedAt:       r.MatchedAt,
			Profile:         p,
			LastMessage:     r.LastMessage,
			UnreadCount:     r.UnreadCount,
			OtherLastReadAt: r.OtherLastReadAt,
		})
	}
	return out, nil
}

func (s *Service) Conversations(ctx context.Context, userID string, limit, offset int) ([]Conversation, error) {
	rows, err := s.repo.Conversations(ctx, userID, nil, limit, offset)
	if err != nil {
		return nil, err
	}
	return s.hydrate(ctx, userID, rows)
}

func (s *Service) Conversation(ctx context.Context, userID, matchID string) (Conversation, error) {
	rows, err := s.repo.Conversations(ctx, userID, &matchID, 1, 0)
	if err != nil {
		return Conversation{}, err
	}
	list, err := s.hydrate(ctx, userID, rows)
	if err != nil {
		return Conversation{}, err
	}
	if len(list) == 0 {
		return Conversation{}, ErrConversationNotFound
	}
	return list[0], nil
}

func (s *Service) Messages(ctx context.Context, userID, matchID string, before *time.Time, limit int) (MessagesResponse, error) {
	m, err := s.member(ctx, matchID, userID)
	if err != nil {
		return MessagesResponse{}, err
	}
	msgs, err := s.repo.Messages(ctx, matchID, m.ClearedAt, before, limit+1)
	if err != nil {
		return MessagesResponse{}, err
	}
	var next *string
	if len(msgs) > limit {
		msgs = msgs[:limit]
		cursor := msgs[len(msgs)-1].CreatedAt.Format(time.RFC3339Nano)
		next = &cursor
	}
	return MessagesResponse{Messages: msgs, NextCursor: next}, nil
}

func (s *Service) Send(ctx context.Context, userID, matchID, body string) (Message, error) {
	normalized, err := NormalizeMessage(body)
	if err != nil {
		return Message{}, err
	}
	m, err := s.member(ctx, matchID, userID)
	if err != nil {
		return Message{}, err
	}
	msg, err := s.repo.InsertMessage(ctx, matchID, userID, normalized)
	if err != nil {
		return Message{}, err
	}
	event := realtime.Event{Type: "message.new", Data: msg}
	s.pub.Publish(m.OtherUserID, event)
	s.pub.Publish(userID, event)
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, matchID string) error {
	m, err := s.member(ctx, matchID, userID)
	if err != nil {
		return err
	}
	at, err := s.repo.MarkRead(ctx, matchID, userID)
	if err != nil {
		return err
	}
	s.pub.Publish(m.OtherUserID, realtime.Event{Type: "conversation.read", Data: ReadEvent{MatchID: matchID, UserID: userID, ReadAt: at}})
	return nil
}

// Clear hides the current history for the caller only.
func (s *Service) Clear(ctx context.Context, userID, matchID string) error {
	if _, err := s.member(ctx, matchID, userID); err != nil {
		return err
	}
	return s.repo.Clear(ctx, matchID, userID)
}

// Unmatch deletes the match and its messages for both members. Swipes are
// kept so the two members are not shown to each other again.
func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	m, err := s.member(ctx, matchID, userID)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteMatch(ctx, matchID); err != nil {
		return err
	}
	event := realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": matchID}}
	s.pub.Publish(m.OtherUserID, event)
	s.pub.Publish(userID, event)
	return nil
}
