package notifications

import (
	"context"
	"errors"
	"log"

	platformerrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/realtime"
)

var ErrNotificationNotFound = platformerrors.NotFound("notification_not_found", "notification not found")

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

// NotifyMatch is best effort: a failure is logged, never surfaced to the
// user action that triggered it.
func (s *Service) NotifyMatch(ctx context.Context, userID, matchID, conversationID, otherFirstName string) {
	n, err := s.repo.Create(ctx, userID, TypeMatch, "Nouveau match", "Vous et "+otherFirstName+" vous plaisez mutuellement. Lancez la conversation !",
		map[string]string{"matchId": matchID, "conversationId": conversationID})
	if err != nil {
		log.Printf(`{"event":"notification_failed","type":"match","error":%q}`, err.Error())
		return
	}
	s.publisher.Publish(userID, realtime.Event{Type: "notification.new", Data: n})
}

func (s *Service) NotifyMessage(ctx context.Context, userID, conversationID, senderFirstName string) {
	n, err := s.repo.CreateMessageIfNoneUnread(ctx, userID, conversationID, "Nouveau message", senderFirstName+" vous a écrit.",
		map[string]string{"conversationId": conversationID})
	if err != nil {
		log.Printf(`{"event":"notification_failed","type":"message","error":%q}`, err.Error())
		return
	}
	if n != nil {
		s.publisher.Publish(userID, realtime.Event{Type: "notification.new", Data: n})
	}
}

func (s *Service) MarkConversationRead(ctx context.Context, userID, conversationID string) {
	if err := s.repo.MarkConversationRead(ctx, userID, conversationID); err != nil {
		log.Printf(`{"event":"notification_mark_failed","error":%q}`, err.Error())
	}
}

func (s *Service) List(ctx context.Context, userID, beforeID string, limit int) (ListResponse, error) {
	items, err := s.repo.List(ctx, userID, beforeID, limit+1)
	if err != nil {
		return ListResponse{}, err
	}
	resp := ListResponse{Notifications: items}
	if len(items) > limit {
		resp.Notifications = items[:limit]
		cursor := items[limit-1].ID
		resp.NextCursor = &cursor
	}
	resp.UnreadCount, err = s.repo.UnreadCount(ctx, userID)
	return resp, err
}

func (s *Service) MarkRead(ctx context.Context, userID, notificationID string) error {
	if err := s.repo.MarkRead(ctx, userID, notificationID); err != nil {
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
