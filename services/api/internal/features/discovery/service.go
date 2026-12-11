package discovery

import (
	"context"
	"errors"
	"strings"
	"time"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
)

const (
	candidatePoolSize = 200
	maxExclude        = 100
)

var (
	ErrOnboardingIncomplete = httpx.Conflict("onboarding_incomplete", "complete your profile, add a photo and share your location to discover profiles")
	ErrInvalidExclude       = httpx.BadRequest("invalid_exclude", "exclude must be a comma separated list of user ids")
)

type ProfileCards interface {
	PublicCards(ctx context.Context, viewerID string, userIDs []string) (map[string]profiles.PublicProfileResponse, error)
}

type Service struct {
	repo        Repository
	cards       ProfileCards
	ranker      Ranker
	includeDemo bool
	now         func() time.Time
}

// NewService builds the discovery service. Demo profiles are hidden when includeDemo is false
// (production), so seeded data can never be mistaken for real members.
func NewService(repo Repository, cards ProfileCards, ranker Ranker, includeDemo bool) *Service {
	return &Service{repo: repo, cards: cards, ranker: ranker, includeDemo: includeDemo, now: time.Now}
}

// Feed returns the next profiles to review. Clients pass the ids still in their local deck as
// exclude so consecutive pages never repeat a profile.
func (s *Service) Feed(ctx context.Context, userID string, limit int, rawExclude string) (FeedResponse, error) {
	exclude, err := parseExclude(rawExclude)
	if err != nil {
		return FeedResponse{}, err
	}
	viewer, err := s.repo.GetViewer(ctx, userID)
	if err != nil {
		if errors.Is(err, errRepoNoProfile) {
			return FeedResponse{}, ErrOnboardingIncomplete
		}
		return FeedResponse{}, err
	}
	if viewer.Latitude == nil || viewer.Longitude == nil || viewer.PhotoCount == 0 {
		return FeedResponse{}, ErrOnboardingIncomplete
	}
	_ = s.repo.TouchActivity(ctx, userID)

	candidates, err := s.repo.Candidates(ctx, viewer, exclude, s.includeDemo, candidatePoolSize)
	if err != nil {
		return FeedResponse{}, err
	}
	ranked := s.ranker.Rank(candidates, viewer.MaxDistanceKm, s.now())
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}

	ids := make([]string, len(ranked))
	for i, c := range ranked {
		ids[i] = c.UserID
	}
	cards, err := s.cards.PublicCards(ctx, userID, ids)
	if err != nil {
		return FeedResponse{}, err
	}
	out := make([]profiles.PublicProfileResponse, 0, len(ids))
	for _, id := range ids {
		if card, ok := cards[id]; ok {
			out = append(out, card)
		}
	}
	return FeedResponse{Profiles: out}, nil
}

func parseExclude(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	if len(parts) > maxExclude {
		return nil, ErrInvalidExclude
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.ToLower(strings.TrimSpace(p))
		if !httpx.IsUUID(p) {
			return nil, ErrInvalidExclude
		}
		out = append(out, p)
	}
	return out, nil
}
