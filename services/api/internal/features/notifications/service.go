package notifications

import (
	"context"
	"encoding/json"
	"log"

	"example.com/api/internal/platform/realtime"
)

const (
	DefaultLimit = 20
	MaxLimit     = 50
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

// Notify stores an in-app notification and pushes it in real time. It is
// best-effort: a failure is logged but never fails the business action that
// triggered it.
func (s *Service) Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) {
	if kind == TypeLike {
		// Collapse "someone liked you": one unread notification is enough.
		if pending, err := s.repo.HasUnread(ctx, userID, kind); err == nil && pending {
			return
		}
	}
	payload, err := json.Marshal(data)
	if err != nil {
		payload = []byte("{}")
	}
	n, err := s.repo.Create(ctx, userID, kind, title, body, payload)
	if err != nil {
		log.Printf(`{"event":"notification_create_failed","type":%q,"error":%q}`, kind, err.Error())
		return
	}
	s.publisher.Publish(userID, realtime.Event{Type: "notification.created", Data: n})
}

func (s *Service) List(ctx context.Context, userID string, before *string, limit int) (ListResponse, error) {
	items, err := s.repo.List(ctx, userID, before, limit)
	if err != nil {
		return ListResponse{}, err
	}
	var next *string
	if len(items) == limit {
		id := items[len(items)-1].ID
		next = &id
	}
	return ListResponse{Notifications: items, NextCursor: next}, nil
}

func (s *Service) UnreadCount(ctx context.Context, userID string) (int, error) {
	return s.repo.UnreadCount(ctx, userID)
}

func (s *Service) MarkRead(ctx context.Context, userID, id string) error {
	return s.repo.MarkRead(ctx, userID, id)
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}
