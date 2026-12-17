package notifications

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var ErrNotificationNotFound = httpx.NewError(http.StatusNotFound, "notification_not_found", "notification not found")

type Service struct {
	repo Repository
	pub  realtime.Publisher
}

func NewService(repo Repository, pub realtime.Publisher) *Service {
	return &Service{repo: repo, pub: pub}
}

// Notify persists a notification and pushes it in real time. Failures are
// logged but never fail the business action that triggered them.
func (s *Service) Notify(ctx context.Context, n NewNotification) {
	created, err := s.repo.Create(ctx, n)
	if err != nil {
		log.Printf(`{"event":"notification_create_failed","type":%q,"error":%q}`, n.Type, err.Error())
		return
	}
	if created != nil && s.pub != nil {
		s.pub.Publish(n.UserID, realtime.Event{Type: "notification.new", Data: created})
	}
}

func (s *Service) List(ctx context.Context, userID string, cursor string, limit int) (ListResponse, error) {
	var before *time.Time
	if cursor != "" {
		t, err := time.Parse(time.RFC3339Nano, cursor)
		if err != nil {
			return ListResponse{}, httpx.NewError(http.StatusBadRequest, "invalid_cursor", "invalid cursor")
		}
		before = &t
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
		next := items[len(items)-1].CreatedAt.Format(time.RFC3339Nano)
		resp.NextCursor = &next
	}
	return resp, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, id string) error {
	if err := s.repo.MarkRead(ctx, userID, id); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrNotificationNotFound
		}
		return err
	}
	return nil
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}

// ForgetUser removes notifications that mention another member (after an
// unmatch or a block) so their name no longer appears.
func (s *Service) ForgetUser(ctx context.Context, userID, otherUserID string) {
	if err := s.repo.DeleteAboutUser(ctx, userID, otherUserID); err != nil {
		log.Printf(`{"event":"notification_forget_failed","error":%q}`, err.Error())
	}
}

// MarkConversationRead clears message notifications once the chat is opened.
func (s *Service) MarkConversationRead(ctx context.Context, userID, conversationID string) {
	if err := s.repo.MarkConversationRead(ctx, userID, conversationID); err != nil {
		log.Printf(`{"event":"notification_mark_conversation_failed","error":%q}`, err.Error())
	}
}
