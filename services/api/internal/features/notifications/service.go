package notifications

import (
	"context"

	"example.com/api/internal/platform/realtime"
)

// Publisher pushes realtime events to connected clients.
type Publisher interface {
	Publish(userID string, event realtime.Event)
}

type Service struct {
	repo Repository
	pub  Publisher
}

func NewService(repo Repository, pub Publisher) *Service {
	return &Service{repo: repo, pub: pub}
}

func (s *Service) List(ctx context.Context, userID string, limit, offset int) ([]Notification, int, error) {
	items, err := s.repo.List(ctx, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	unread, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	return items, unread, nil
}

func (s *Service) UnreadCount(ctx context.Context, userID string) (int, error) {
	return s.repo.UnreadCount(ctx, userID)
}

func (s *Service) MarkRead(ctx context.Context, userID, id string) (Notification, error) {
	return s.repo.MarkRead(ctx, userID, id)
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}

// MarkConversationRead clears message notifications once a thread is read.
func (s *Service) MarkConversationRead(ctx context.Context, userID, conversationID string) error {
	return s.repo.MarkConversationRead(ctx, userID, conversationID)
}

// Notify records an in-app notification (respecting the member's
// preferences) and pings their connected devices.
func (s *Service) Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) error {
	dedupe := ""
	if kind == TypeMessage {
		dedupe = data["conversationId"]
	}
	created, err := s.repo.Create(ctx, Notification{UserID: userID, Type: kind, Title: title, Body: body, Data: data}, dedupe)
	if err != nil {
		return err
	}
	if created && s.pub != nil {
		s.pub.Publish(userID, realtime.Event{"type": "notification", "kind": kind})
	}
	return nil
}
