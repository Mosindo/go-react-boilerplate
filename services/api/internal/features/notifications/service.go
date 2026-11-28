package notifications

import (
	"context"
	"unicode/utf8"

	"example.com/api/internal/platform/httpx"
)

const (
	defaultLimit = 30
	maxLimit     = 100
	previewRunes = 90
)

type Publisher interface {
	Publish(userID string, eventType string, data any)
}

// Service owns the in-app inbox. Notifications are only created by the
// server in reaction to domain events (match, message); clients cannot
// create them.
type Service struct {
	repo      Repository
	publisher Publisher
}

func NewService(repo Repository, publisher Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

func (s *Service) NotifyMatch(ctx context.Context, userID, otherUserID, otherFirstName, conversationID string) error {
	n, err := s.repo.CreateMatch(ctx, userID, otherUserID, conversationID,
		"Nouveau match !", "Vous et "+otherFirstName+" vous plaisez mutuellement. Lancez la conversation.")
	if err != nil {
		return err
	}
	s.publish(userID, n)
	return nil
}

func (s *Service) NotifyMessage(ctx context.Context, userID, senderID, conversationID, preview string) error {
	n, err := s.repo.UpsertMessage(ctx, userID, senderID, conversationID, Preview(preview))
	if err != nil {
		return err
	}
	s.publish(userID, n)
	return nil
}

func (s *Service) publish(userID string, n Notification) {
	if s.publisher != nil {
		s.publisher.Publish(userID, "notification.created", n)
	}
}

func (s *Service) List(ctx context.Context, userID, rawCursor string, limit int) (NotificationsResponse, error) {
	cursor, err := httpx.DecodeCursor(rawCursor)
	if err != nil {
		return NotificationsResponse{}, err
	}
	if limit <= 0 || limit > maxLimit {
		limit = defaultLimit
	}
	items, err := s.repo.List(ctx, userID, cursor, limit+1)
	if err != nil {
		return NotificationsResponse{}, err
	}
	unread, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return NotificationsResponse{}, err
	}
	resp := NotificationsResponse{UnreadCount: unread}
	if len(items) > limit {
		items = items[:limit]
		last := items[len(items)-1]
		next := httpx.EncodeCursor(last.CreatedAt, last.ID)
		resp.NextCursor = &next
	}
	resp.Notifications = items
	return resp, nil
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

// Preview shortens a message for the notification body.
func Preview(text string) string {
	if utf8.RuneCountInString(text) <= previewRunes {
		return text
	}
	runes := []rune(text)
	return string(runes[:previewRunes-1]) + "…"
}
