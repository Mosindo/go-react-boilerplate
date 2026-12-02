package notifications

import (
	"context"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/httpx"
)

var (
	ErrNotFound      = apperr.NotFound("notification_not_found", "Notification introuvable.")
	ErrInvalidCursor = apperr.BadRequest("invalid_cursor", "Pagination invalide.")
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, userID, rawCursor string, limit int) (ListResponse, error) {
	cursor, err := httpx.DecodeCursor(rawCursor)
	if err != nil {
		return ListResponse{}, ErrInvalidCursor
	}
	list, err := s.repo.List(ctx, userID, cursor, limit)
	if err != nil {
		return ListResponse{}, err
	}
	out := ListResponse{Notifications: list}
	if len(list) == limit {
		last := list[len(list)-1]
		out.NextCursor = httpx.EncodeCursor(last.CreatedAt, last.ID)
	}
	return out, nil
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

func (s *Service) Badges(ctx context.Context, userID string) (Badges, error) {
	return s.repo.Badges(ctx, userID)
}
