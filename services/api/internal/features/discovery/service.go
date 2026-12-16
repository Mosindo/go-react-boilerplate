package discovery

import (
	"context"
	"log"

	"example.com/api/internal/features/profiles"
)

type CardHydrator interface {
	Hydrate(ctx context.Context, viewerID string, rows []profiles.CardRow) ([]profiles.Card, error)
}

type Service struct {
	repo     Repository
	hydrator CardHydrator
}

func NewService(repo Repository, hydrator CardHydrator) *Service {
	return &Service{repo: repo, hydrator: hydrator}
}

// Feed returns the next batch of profiles to review. There is no offset: once
// a profile is liked or passed it leaves the feed, so the next call naturally
// returns fresh profiles.
func (s *Service) Feed(ctx context.Context, userID string, limit int) ([]profiles.Card, error) {
	complete, err := s.repo.ProfileComplete(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !complete {
		return nil, ErrProfileIncomplete
	}
	if err := s.repo.TouchActivity(ctx, userID); err != nil {
		log.Printf(`{"event":"touch_activity_error","error":%q}`, err.Error())
	}
	rows, err := s.repo.Candidates(ctx, userID, limit)
	if err != nil {
		return nil, err
	}
	return s.hydrator.Hydrate(ctx, userID, rows)
}
