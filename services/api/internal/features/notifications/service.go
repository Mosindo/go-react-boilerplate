package notifications

import (
	"context"
	"log"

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

// List returns a page and whether more items exist (fetches limit+1 rows).
func (s *Service) List(ctx context.Context, userID string, limit, offset int) ([]Notification, bool, error) {
	if limit <= 0 || limit > maxLimit {
		limit = defaultLimit
	}
	items, err := s.repo.List(ctx, userID, limit+1, offset)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	return items, hasMore, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, notificationID string) (Notification, error) {
	return s.repo.MarkRead(ctx, userID, notificationID)
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}

func (s *Service) Badges(ctx context.Context, userID string) (Badges, error) {
	return s.repo.Badges(ctx, userID)
}

// Notify is the internal entry point used by other features (never exposed
// over HTTP: clients cannot forge notifications). Failures are logged and do
// not break the originating action.
func (s *Service) Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) {
	n, err := s.repo.Create(ctx, userID, kind, title, body, data)
	if err != nil {
		log.Printf(`{"event":"notification_create_failed","user_id":%q,"error":%q}`, userID, err.Error())
		return
	}
	s.publisher.Publish(userID, realtime.Event{Type: realtime.EventNotification, Data: n})
}
