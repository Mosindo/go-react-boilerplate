package notifications

import (
	"context"
	"log"

	"example.com/api/internal/platform/realtime"
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

// Notify stores a notification and pushes it in real time. Failures are
// logged, never propagated: a notification must not break the action that
// triggered it.
func (s *Service) Notify(ctx context.Context, userID, typ, title, body string, data map[string]string) {
	n, err := s.repo.Create(ctx, userID, typ, title, body, data)
	if err != nil {
		log.Printf(`{"event":"notification_create_error","type":%q,"error":%q}`, typ, err.Error())
		return
	}
	s.publisher.Publish(userID, realtime.Event{Type: realtime.EventNotificationCreated, Data: n})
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
	if items == nil {
		items = []Notification{}
	}
	return ListResponse{Notifications: items, UnreadCount: unread, HasMore: hasMore}, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, id string) error {
	return s.repo.MarkRead(ctx, userID, id)
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}
