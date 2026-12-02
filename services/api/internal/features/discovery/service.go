package discovery

import (
	"context"
	"time"

	"example.com/api/internal/features/profiles"
)

// candidatePool bounds how many eligible profiles are ranked per request: the cost of a
// feed request stays proportional to the page, not to the size of the user base.
const candidatePool = 100

type CardLoader interface {
	Cards(ctx context.Context, viewerID string, userIDs []string) ([]profiles.PublicProfile, error)
}

type Service struct {
	repo        Repository
	cards       CardLoader
	ranker      Ranker
	includeDemo bool
	now         func() time.Time
}

// NewService builds the feed. includeDemo controls whether seeded demo profiles may be
// shown (never in production).
func NewService(repo Repository, cards CardLoader, ranker Ranker, includeDemo bool) *Service {
	return &Service{repo: repo, cards: cards, ranker: ranker, includeDemo: includeDemo, now: time.Now}
}

func (s *Service) Feed(ctx context.Context, userID string, limit int) ([]profiles.PublicProfile, error) {
	viewer, err := s.repo.Viewer(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !viewer.Ready {
		return nil, profiles.ErrProfileRequired
	}
	candidates, err := s.repo.Candidates(ctx, userID, s.includeDemo, candidatePool)
	if err != nil {
		return nil, err
	}
	ranked := s.ranker.Rank(s.now(), viewer.MaxDistanceKm, candidates)
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	ids := make([]string, len(ranked))
	for i, c := range ranked {
		ids[i] = c.UserID
	}
	return s.cards.Cards(ctx, userID, ids)
}
