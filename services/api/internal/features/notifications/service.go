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

// Notify stores a notification and pushes it to the user's live connections.
// Notifications are only created by the server (never by clients).
func (s *Service) Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) error {
	n, err := s.repo.Create(ctx, userID, kind, title, body, data)
	if err != nil {
		return err
	}
	s.publisher.Publish(userID, realtime.Event{Type: "notification.new", Data: n})
	return nil
}

func (s *Service) List(ctx context.Context, userID string, limit, offset int) (ListResponse, error) {
	items, err := s.repo.List(ctx, userID, limit+1, offset)
	if err != nil {
		return ListResponse{}, err
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	unread, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return ListResponse{}, err
	}
	return ListResponse{Notifications: items, UnreadCount: unread, HasMore: hasMore}, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, notificationID string) error {
	return s.repo.MarkRead(ctx, userID, notificationID)
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}
