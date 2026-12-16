package notifications

import (
	"context"
	"log"

	"example.com/api/internal/platform/realtime"
)

// Notifications are only ever created by the server (matches, messages);
// clients can read and acknowledge them but never create them.
type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

func (s *Service) List(ctx context.Context, userID string, limit, offset int) (ListResponse, error) {
	items, err := s.repo.List(ctx, userID, limit, offset)
	if err != nil {
		return ListResponse{}, err
	}
	unread, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return ListResponse{}, err
	}
	return ListResponse{Notifications: items, UnreadCount: unread}, nil
}

func (s *Service) UnreadCount(ctx context.Context, userID string) (int, error) {
	return s.repo.UnreadCount(ctx, userID)
}

func (s *Service) MarkRead(ctx context.Context, userID, notificationID string) error {
	return s.repo.MarkRead(ctx, userID, notificationID)
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}

// MarkConversationRead acknowledges message notifications of a conversation.
func (s *Service) MarkConversationRead(ctx context.Context, userID, matchID string) {
	if err := s.repo.MarkMatchMessagesRead(ctx, userID, matchID); err != nil {
		log.Printf(`{"event":"notification_mark_error","error":%q}`, err.Error())
	}
}

// Notify stores a notification and pushes it in real time. Failures are
// logged: a notification must never fail the business action behind it.
func (s *Service) Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) {
	n, err := s.repo.Create(ctx, userID, kind, title, body, data)
	if err != nil {
		log.Printf(`{"event":"notification_create_error","type":%q,"error":%q}`, kind, err.Error())
		return
	}
	s.publisher.Publish(ctx, []string{userID}, realtime.Event{Type: "notification.created", Data: n})
}
