package notifications

import (
	"context"
	"log"
	"time"

	"example.com/api/internal/platform/realtime"
)

const (
	defaultLimit = 20
	maxLimit     = 50
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

func (s *Service) List(ctx context.Context, userID string, before *time.Time, limit int) (ListResponse, error) {
	if limit <= 0 || limit > maxLimit {
		limit = defaultLimit
	}
	items, err := s.repo.List(ctx, userID, before, limit)
	if err != nil {
		return ListResponse{}, err
	}
	unread, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return ListResponse{}, err
	}
	resp := ListResponse{Notifications: items, UnreadCount: unread}
	if len(items) == limit {
		cursor := items[len(items)-1].CreatedAt.UTC().Format(time.RFC3339Nano)
		resp.NextCursor = &cursor
	}
	return resp, nil
}

// Notify stores a notification and pushes it in real time. Failures are logged
// and never break the business action that triggered the notification.
func (s *Service) Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) {
	n, err := s.repo.Create(ctx, userID, kind, title, body, data)
	if err != nil {
		log.Printf(`{"event":"notification_create_failed","type":%q,"error":%q}`, kind, err.Error())
		return
	}
	if s.publisher != nil {
		s.publisher.Publish(userID, realtime.Event{Type: "notification.created", Data: n})
	}
}

func (s *Service) MarkRead(ctx context.Context, userID, notificationID string) (Notification, error) {
	return s.repo.MarkRead(ctx, userID, notificationID)
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}

func (s *Service) UnreadCount(ctx context.Context, userID string) (int, error) {
	return s.repo.UnreadCount(ctx, userID)
}
