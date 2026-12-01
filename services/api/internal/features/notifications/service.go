package notifications

import (
	"context"
	"encoding/json"
	"log"

	"example.com/api/internal/platform/realtime"
)

// Notification types emitted by the platform.
const (
	TypeMatch = "match"
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

func (s *Service) List(ctx context.Context, userID string, limit, offset int) (NotificationsResponse, error) {
	items, err := s.repo.List(ctx, userID, limit, offset)
	if err != nil {
		return NotificationsResponse{}, err
	}
	unread, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return NotificationsResponse{}, err
	}
	return NotificationsResponse{Notifications: items, UnreadCount: unread}, nil
}

func (s *Service) UnreadCount(ctx context.Context, userID string) (int, error) {
	return s.repo.UnreadCount(ctx, userID)
}

func (s *Service) MarkRead(ctx context.Context, userID, notificationID string) (Notification, error) {
	return s.repo.MarkRead(ctx, userID, notificationID)
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}

// Notify persists a server-generated notification and pushes it in real
// time. Failures are logged, never propagated: a notification must not
// break the business action that triggered it.
func (s *Service) Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) {
	payload, err := json.Marshal(data)
	if err != nil {
		payload = []byte("{}")
	}
	n, err := s.repo.Create(ctx, userID, kind, title, body, payload)
	if err != nil {
		log.Printf(`{"event":"notification_create_error","type":%q,"error":%q}`, kind, err.Error())
		return
	}
	if s.publisher != nil {
		s.publisher.Publish(userID, "notification.created", n)
	}
}
