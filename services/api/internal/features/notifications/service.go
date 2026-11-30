package notifications

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/realtime"
)

var ErrNotFound = apperr.NotFound("notification_not_found", "notification not found")

type Service struct {
	repo Repository
	pub  realtime.Publisher
}

func NewService(repo Repository, pub realtime.Publisher) *Service {
	return &Service{repo: repo, pub: pub}
}

// Notify stores an in-app notification and pushes it in real time. Failures
// are logged but never break the business action that triggered them.
func (s *Service) Notify(ctx context.Context, userID, typ, title, body string, data map[string]string) {
	raw, err := json.Marshal(data)
	if err != nil {
		raw = []byte("{}")
	}
	n, err := s.repo.Create(ctx, userID, typ, title, body, raw)
	if err != nil {
		log.Printf(`{"event":"notification_create_failed","type":%q,"error":%q}`, typ, err.Error())
		return
	}
	s.pub.Publish(userID, realtime.Event{Type: "notification.new", Data: n})
}

func (s *Service) List(ctx context.Context, userID string, before *time.Time, limit int) (ListResponse, error) {
	items, err := s.repo.List(ctx, userID, before, limit+1)
	if err != nil {
		return ListResponse{}, err
	}
	var next *string
	if len(items) > limit {
		items = items[:limit]
		cursor := items[len(items)-1].CreatedAt.Format(time.RFC3339Nano)
		next = &cursor
	}
	unread, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return ListResponse{}, err
	}
	return ListResponse{Notifications: items, NextCursor: next, UnreadCount: unread}, nil
}

func (s *Service) UnreadCount(ctx context.Context, userID string) (int, error) {
	return s.repo.UnreadCount(ctx, userID)
}

func (s *Service) MarkRead(ctx context.Context, userID, id string) error {
	ok, err := s.repo.MarkRead(ctx, userID, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}
