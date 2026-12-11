package notifications

import (
	"context"
	"encoding/json"
	"errors"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var ErrNotificationNotFound = httpx.NotFound("notification_not_found", "notification not found")

// Notifier is the interface other features depend on to notify a member.
type Notifier interface {
	Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) error
}

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

// Notify stores an in-app notification and pushes it to the member's live connections.
func (s *Service) Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) error {
	if data == nil {
		data = map[string]string{}
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	n, err := s.repo.Create(ctx, userID, kind, title, body, payload)
	if err != nil {
		return err
	}
	s.publisher.Publish(userID, "notification.created", n)
	return nil
}

func (s *Service) List(ctx context.Context, userID string, limit, offset int) (ListResponse, error) {
	items, err := s.repo.List(ctx, userID, limit+1, offset)
	if err != nil {
		return ListResponse{}, err
	}
	var next *int
	if len(items) > limit {
		items = items[:limit]
		n := offset + limit
		next = &n
	}
	unread, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return ListResponse{}, err
	}
	return ListResponse{Notifications: items, UnreadCount: unread, NextOffset: next}, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, notificationID string) error {
	err := s.repo.MarkRead(ctx, userID, notificationID)
	if errors.Is(err, errRepoNotFound) {
		return ErrNotificationNotFound
	}
	return err
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}
