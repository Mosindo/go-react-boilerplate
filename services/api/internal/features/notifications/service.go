package notifications

import (
	"context"

	"example.com/api/internal/platform/httpx"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, userID string, limit int, cursor *httpx.Cursor) (Page, error) {
	items, err := s.repo.List(ctx, userID, limit+1, cursor)
	if err != nil {
		return Page{}, err
	}
	var next *httpx.Cursor
	if len(items) > limit {
		items = items[:limit]
		last := items[len(items)-1]
		next = &httpx.Cursor{Time: last.CreatedAt, ID: last.ID}
	}
	unread, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return Page{}, err
	}
	return Page{Notifications: items, UnreadCount: unread, NextCursor: httpx.EncodeCursor(next)}, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, id string) error {
	return s.repo.MarkRead(ctx, userID, id)
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}

func (s *Service) Badges(ctx context.Context, userID string) (Badges, error) {
	return s.repo.Badges(ctx, userID)
}
