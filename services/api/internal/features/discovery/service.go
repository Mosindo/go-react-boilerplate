package discovery

import (
	"context"
	"log"
	"net/http"
	"time"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
)

var ErrProfileIncomplete = httpx.NewError(http.StatusConflict, "profile_incomplete", "complete your profile (photo, location, preferences) to discover members")

type Hydrator interface {
	Hydrate(ctx context.Context, viewerID string, ids []string) ([]profiles.PublicProfile, error)
}

type Service struct {
	repo     Repository
	ranker   Ranker
	hydrator Hydrator
	now      func() time.Time
}

func NewService(repo Repository, ranker Ranker, hydrator Hydrator) *Service {
	return &Service{repo: repo, ranker: ranker, hydrator: hydrator, now: time.Now}
}

func (s *Service) Next(ctx context.Context, userID string, limit int) (Response, error) {
	ready, err := s.repo.ViewerReady(ctx, userID)
	if err != nil {
		return Response{}, err
	}
	if !ready {
		return Response{}, ErrProfileIncomplete
	}
	if err := s.repo.Touch(ctx, userID); err != nil {
		log.Printf(`{"event":"discovery_touch_failed","error":%q}`, err.Error())
	}

	poolSize := limit * poolFactor
	if poolSize > maxPool {
		poolSize = maxPool
	}
	candidates, err := s.repo.Candidates(ctx, userID, poolSize)
	if err != nil {
		return Response{}, err
	}
	ranked := s.ranker.Rank(candidates, s.now())
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	ids := make([]string, 0, len(ranked))
	for _, c := range ranked {
		ids = append(ids, c.UserID)
	}
	list, err := s.hydrator.Hydrate(ctx, userID, ids)
	if err != nil {
		return Response{}, err
	}
	return Response{Profiles: list}, nil
}
