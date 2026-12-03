package matches

import (
	"context"
	"time"
	"unicode/utf8"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

type ProfileLoader interface {
	PublicProfiles(ctx context.Context, viewerID string, ids []string) (map[string]profiles.PublicProfile, error)
}

type Service struct {
	repo      Repository
	profiles  ProfileLoader
	publisher realtime.Publisher
}

func NewService(repo Repository, loader ProfileLoader, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, profiles: loader, publisher: publisher}
}

func (s *Service) toMatches(ctx context.Context, userID string, rows []matchRow) ([]Match, error) {
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.OtherID)
	}
	loaded, err := s.profiles.PublicProfiles(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Match, 0, len(rows))
	for _, r := range rows {
		p, ok := loaded[r.OtherID]
		if !ok {
			continue
		}
		out = append(out, Match{
			ID: r.ID, User: p, CreatedAt: r.CreatedAt, LastMessage: r.LastMessage,
			UnreadCount: r.UnreadCount, OtherLastReadAt: r.OtherLastReadAt,
		})
	}
	return out, nil
}

func (s *Service) List(ctx context.Context, userID string, before *time.Time, limit int) (ListResponse, error) {
	rows, err := s.repo.List(ctx, userID, before, limit)
	if err != nil {
		return ListResponse{}, err
	}
	items, err := s.toMatches(ctx, userID, rows)
	if err != nil {
		return ListResponse{}, err
	}
	var next *string
	if len(rows) == limit {
		cursor := rows[len(rows)-1].Activity.UTC().Format(time.RFC3339Nano)
		next = &cursor
	}
	return ListResponse{Matches: items, NextCursor: next}, nil
}

func (s *Service) Get(ctx context.Context, userID, matchID string) (Match, error) {
	row, err := s.repo.Get(ctx, matchID, userID)
	if err != nil {
		return Match{}, err
	}
	items, err := s.toMatches(ctx, userID, []matchRow{row})
	if err != nil {
		return Match{}, err
	}
	if len(items) == 0 {
		return Match{}, ErrNotFound
	}
	return items[0], nil
}

func (s *Service) Messages(ctx context.Context, userID, matchID string, beforeID *string, limit int) (MessagesResponse, error) {
	match, err := s.repo.Get(ctx, matchID, userID)
	if err != nil {
		return MessagesResponse{}, err
	}
	msgs, err := s.repo.Messages(ctx, matchID, beforeID, limit)
	if err != nil {
		return MessagesResponse{}, err
	}
	var next *string
	if len(msgs) == limit {
		id := msgs[len(msgs)-1].ID
		next = &id
	}
	// Return the page in chronological order.
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	return MessagesResponse{Messages: msgs, NextCursor: next, OtherLastReadAt: match.OtherLastReadAt}, nil
}

// NormalizeBody trims a message and enforces length limits.
func NormalizeBody(raw string) (string, error) {
	body, ok := profiles.NormalizeText(raw, MaxMessageRunes)
	if !ok {
		return "", ErrTooLong
	}
	if utf8.RuneCountInString(body) == 0 {
		return "", ErrEmptyMessage
	}
	return body, nil
}

func (s *Service) Send(ctx context.Context, userID, matchID, raw string) (Message, error) {
	body, err := NormalizeBody(raw)
	if err != nil {
		return Message{}, err
	}
	msg, otherID, err := s.repo.InsertMessage(ctx, matchID, userID, body)
	if err != nil {
		return Message{}, err
	}
	event := realtime.Event{Type: "message.created", Data: msg}
	s.publisher.Publish(otherID, event)
	s.publisher.Publish(userID, event)
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, matchID string) (time.Time, error) {
	readAt, otherID, err := s.repo.MarkRead(ctx, matchID, userID)
	if err != nil {
		return time.Time{}, err
	}
	s.publisher.Publish(otherID, realtime.Event{Type: "match.read", Data: map[string]any{
		"matchId": matchID, "readAt": readAt,
	}})
	s.publisher.Publish(userID, realtime.Event{Type: "match.read.self", Data: map[string]any{
		"matchId": matchID, "readAt": readAt,
	}})
	return readAt, nil
}

func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	otherID, err := s.repo.Delete(ctx, matchID, userID)
	if err != nil {
		return err
	}
	removed := realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": matchID}}
	s.publisher.Publish(otherID, removed)
	s.publisher.Publish(userID, removed)
	return nil
}

func (s *Service) UnreadTotal(ctx context.Context, userID string) (int, error) {
	return s.repo.UnreadTotal(ctx, userID)
}
