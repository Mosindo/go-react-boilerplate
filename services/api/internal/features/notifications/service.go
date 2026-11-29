package notifications

import (
	"context"

	"example.com/api/internal/platform/realtime"
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

func (s *Service) List(ctx context.Context, userID string, limit, offset int) ([]Notification, int, error) {
	items, err := s.repo.List(ctx, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	unread, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	return items, unread, nil
}

// Notify stores an in-app notification and pushes it to the user's live
// connections. It is only called by server-side features, never by clients.
func (s *Service) Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) (Notification, error) {
	n, err := s.repo.Create(ctx, userID, kind, title, body, data)
	if err != nil {
		return Notification{}, err
	}
	s.publisher.Publish(userID, realtime.Event{Type: realtime.EventNotificationCreated, Data: toResponse(n)})
	return n, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, notificationID string) (Notification, error) {
	return s.repo.MarkRead(ctx, userID, notificationID)
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}
