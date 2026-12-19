package discovery

import (
	"context"
	"errors"
	"strings"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrProfileIncomplete = errors.New("complete your profile first")
	ErrSelfSwipe         = errors.New("you cannot swipe yourself")
	ErrInvalidDirection  = errors.New("direction must be like or pass")
	ErrAlreadySwiped     = errors.New("you already answered this profile")
	ErrTargetUnavailable = errors.New("this profile is no longer available")
)

// ProfileService is the subset of profiles.Service discovery depends on.
type ProfileService interface {
	IsComplete(ctx context.Context, userID string) (bool, error)
	Cards(ctx context.Context, viewerID string, userIDs []string) ([]profiles.Card, error)
}

type MatchNotifier interface {
	MatchCreated(ctx context.Context, matchID string, userIDs [2]string, firstNames [2]string)
}

type Service struct {
	repo        Repository
	profiles    ProfileService
	notifier    MatchNotifier
	publisher   realtime.Publisher
	includeDemo bool
}

func NewService(repo Repository, p ProfileService, n MatchNotifier, pub realtime.Publisher, includeDemo bool) *Service {
	return &Service{repo: repo, profiles: p, notifier: n, publisher: pub, includeDemo: includeDemo}
}

func (s *Service) requireComplete(ctx context.Context, userID string) error {
	ok, err := s.profiles.IsComplete(ctx, userID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrProfileIncomplete
	}
	return nil
}

func (s *Service) Feed(ctx context.Context, viewerID string, limit int) ([]profiles.Card, error) {
	if err := s.requireComplete(ctx, viewerID); err != nil {
		return nil, err
	}
	if err := s.repo.TouchActivity(ctx, viewerID); err != nil {
		return nil, err
	}
	ids, err := s.repo.Candidates(ctx, viewerID, s.includeDemo, limit)
	if err != nil {
		return nil, err
	}
	return s.profiles.Cards(ctx, viewerID, ids)
}

func (s *Service) Swipe(ctx context.Context, swiperID, targetID, direction string) (SwipeResponse, error) {
	targetID = strings.ToLower(strings.TrimSpace(targetID))
	if direction != DirectionLike && direction != DirectionPass {
		return SwipeResponse{}, ErrInvalidDirection
	}
	if swiperID == targetID {
		return SwipeResponse{}, ErrSelfSwipe
	}
	if err := s.requireComplete(ctx, swiperID); err != nil {
		return SwipeResponse{}, err
	}

	created, err := s.repo.Swipe(ctx, swiperID, targetID, direction, s.includeDemo)
	if err != nil {
		if errors.Is(err, errAlreadySwiped) {
			return SwipeResponse{}, ErrAlreadySwiped
		}
		return SwipeResponse{}, err
	}
	if created == nil {
		return SwipeResponse{Matched: false}, nil
	}

	cards, err := s.profiles.Cards(ctx, swiperID, []string{targetID})
	if err != nil {
		return SwipeResponse{}, err
	}
	info := &MatchInfo{ID: created.ID, CreatedAt: created.CreatedAt}
	if len(cards) == 1 {
		info.Profile = cards[0]
	}

	if names, err := s.repo.FirstNames(ctx, swiperID, targetID); err == nil {
		s.notifier.MatchCreated(ctx, created.ID, [2]string{swiperID, targetID}, names)
	}
	// The other user learns about the match in real time; their own card for
	// the swiper is fetched by the client from GET /matches.
	s.publisher.Publish(ctx, []string{targetID}, realtime.Event{Type: "match.new", Data: map[string]string{"matchId": created.ID}})

	return SwipeResponse{Matched: true, Match: info}, nil
}
