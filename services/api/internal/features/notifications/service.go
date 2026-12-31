package notifications

import (
	"context"
	"errors"
	"log"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/push"
	"example.com/api/internal/platform/realtime"
)

var ErrNotificationNotFound = apperr.NotFound("notification_not_found", "notification not found")

type Service struct {
	repo      Repository
	publisher realtime.Publisher
	push      pusher
}

// NewService creates the service. A nil sender disables phone pushes.
func NewService(repo Repository, publisher realtime.Publisher, sender push.Sender) *Service {
	return &Service{
		repo: repo, publisher: publisher,
		push: pusher{sender: sender, slots: make(chan struct{}, maxActivePushes)},
	}
}

func (s *Service) List(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) (ListResponse, error) {
	items, err := s.repo.List(ctx, userID, cursor, limit+1)
	if err != nil {
		return ListResponse{}, err
	}
	resp := ListResponse{Notifications: items}
	if len(items) > limit {
		resp.Notifications = items[:limit]
		last := resp.Notifications[limit-1]
		next := httpx.EncodeCursor(last.CreatedAt, last.ID)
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
	return nil
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}

// Notify stores an in-app notification, publishes it in realtime and alerts the
// phones of the user. Failures
// are logged and never break the business action that triggered them.
// Likes are collapsed: while a "like" notification is unread, new likes
// refresh it instead of piling up, and phones are not alerted again.
func (s *Service) Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) {
	if kind == TypeLikeReceived {
		if n, ok, err := s.repo.Collapse(ctx, userID, kind); err == nil && ok {
			s.publisher.Publish(userID, realtime.Event{Type: "notification.new", Data: n})
			return
		}
	}
	n, err := s.repo.Create(ctx, userID, kind, title, body, data)
	if err != nil {
		log.Printf(`{"event":"notification_create_failed","type":%q,"error":%q}`, kind, err.Error())
		return
	}
	s.publisher.Publish(userID, realtime.Event{Type: "notification.new", Data: n})

	pushData := map[string]string{"type": kind}
	if id := data["conversationId"]; id != "" {
		pushData["conversationId"] = id
	}
	// Only the title, which names nobody: see push.Message.
	s.Push(userID, push.Message{Title: title, Body: "Ouvrez Meetsme pour en savoir plus.", Data: pushData}, 0, nil)
}

// Withdraw removes the unread notifications of a kind once what they announced
// no longer exists. Like Notify, it never breaks the action that triggered it.
func (s *Service) Withdraw(ctx context.Context, userID, kind string) {
	if err := s.repo.DeleteUnread(ctx, userID, kind); err != nil {
		log.Printf(`{"event":"notification_withdraw_failed","type":%q,"error":%q}`, kind, err.Error())
	}
}
