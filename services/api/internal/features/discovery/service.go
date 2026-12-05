package discovery

import (
	"context"
	"log"

	"example.com/api/internal/features/profiles"
	platformerrors "example.com/api/internal/platform/errors"
)

var ErrProfileIncomplete = platformerrors.Forbidden("profile_incomplete", "complete your profile (details, preferences and a photo) to discover people")

type ProfileService interface {
	IsComplete(ctx context.Context, userID string) (bool, error)
	Cards(ctx context.Context, viewerID string, userIDs []string) (map[string]profiles.Card, error)
}

type Service struct {
	repo     Repository
	profiles ProfileService
}

func NewService(repo Repository, profileService ProfileService) *Service {
	return &Service{repo: repo, profiles: profileService}
}

// Candidates returns the next batch of ranked profiles. Swiped profiles are
// excluded server-side, so no offset is needed: the client passes the ids it
// still holds in its local queue to avoid duplicates.
func (s *Service) Candidates(ctx context.Context, userID string, exclude []string, limit int) ([]profiles.Card, error) {
	complete, err := s.profiles.IsComplete(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !complete {
		return nil, ErrProfileIncomplete
	}
	if err := s.repo.TouchActivity(ctx, userID); err != nil {
		log.Printf(`{"event":"touch_activity_failed","error":%q}`, err.Error())
	}

	ranked, err := s.repo.Candidates(ctx, userID, exclude, limit)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(ranked))
	for _, c := range ranked {
		ids = append(ids, c.UserID)
	}
	cards, err := s.profiles.Cards(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]profiles.Card, 0, len(ranked))
	for _, c := range ranked {
		if card, ok := cards[c.UserID]; ok {
			out = append(out, card)
		}
	}
	return out, nil
}
