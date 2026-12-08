package notifications

import (
	"context"
	"errors"
	"log"
	"time"

	apperrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrNotificationNotFound = apperrors.NotFound("notification_not_found", "notification not found")
	ErrInvalidCursor        = apperrors.BadRequest("invalid_cursor", "invalid cursor")
)

const (
	EventNotificationNew = "notification.new"
	EventUnreadChanged   = "notification.unread"
)

type Service struct {
	repo Repository
	pub  realtime.Publisher
}

func NewService(repo Repository, pub realtime.Publisher) *Service {
	return &Service{repo: repo, pub: pub}
}

// Notify stores a notification and pushes it to the user's live connections.
// Failures are logged, never propagated: a notification must not break the
// business action (a match, a message) that triggered it.
func (s *Service) Notify(ctx context.Context, in Input) {
	n, err := s.repo.Upsert(ctx, in)
	if err != nil {
		log.Printf(`{"event":"notification_store_failed","type":%q,"error":%q}`, in.Type, err.Error())
		return
	}
	s.pub.Publish(in.UserID, realtime.Event{Type: EventNotificationNew, Data: n})
}

func (s *Service) List(ctx context.Context, userID, cursor string, limit int) (ListResponse, error) {
	var before *time.Time
	if cursor != "" {
		t, err := time.Parse(time.RFC3339Nano, cursor)
		if err != nil {
			return ListResponse{}, ErrInvalidCursor
		}
		before = &t
	}
	items, err := s.repo.List(ctx, userID, before, limit)
	if err != nil {
		return ListResponse{}, err
	}
	resp := ListResponse{Notifications: items}
	if len(items) == limit {
		next := items[len(items)-1].CreatedAt.Format(time.RFC3339Nano)
		resp.NextCursor = &next
	}
	return resp, nil
}

func (s *Service) UnreadCount(ctx context.Context, userID string) (int, error) {
	return s.repo.UnreadCount(ctx, userID)
}

func (s *Service) MarkRead(ctx context.Context, userID, id string) error {
	if err := s.repo.MarkRead(ctx, userID, id); err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrNotificationNotFound
		}
		return err
	}
	s.pub.Publish(userID, realtime.Event{Type: EventUnreadChanged})
	return nil
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	if err := s.repo.MarkAllRead(ctx, userID); err != nil {
		return err
	}
	s.pub.Publish(userID, realtime.Event{Type: EventUnreadChanged})
	return nil
}

// MarkRefRead clears the grouped notification of a reference (e.g. a chat that
// has just been read).
func (s *Service) MarkRefRead(ctx context.Context, userID, kind, refID string) {
	if err := s.repo.MarkRefRead(ctx, userID, kind, refID); err != nil {
		log.Printf(`{"event":"notification_mark_ref_failed","error":%q}`, err.Error())
		return
	}
	s.pub.Publish(userID, realtime.Event{Type: EventUnreadChanged})
}
