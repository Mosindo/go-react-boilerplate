package discovery

import (
	"context"
	"errors"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	apperrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrProfileIncomplete = apperrors.Conflict("profile_incomplete", "complete your profile (name, birthdate, gender and at least one photo) to start discovering")
	ErrSelfSwipe         = apperrors.BadRequest("self_swipe", "you cannot swipe on yourself")
	ErrAlreadySwiped     = apperrors.Conflict("already_swiped", "you already responded to this profile")
	ErrNotSwipeable      = apperrors.NotFound("profile_not_found", "profile not available")
)

const EventMatchNew = "match.new"

type ProfileReader interface {
	IsComplete(ctx context.Context, userID string) (bool, error)
	Cards(ctx context.Context, viewerID string, userIDs []string) (map[string]profiles.Card, error)
	Summaries(ctx context.Context, userIDs []string) (map[string]profiles.Summary, error)
}

type Notifier interface {
	Notify(ctx context.Context, in notifications.Input)
}

type Service struct {
	repo     Repository
	profiles ProfileReader
	notifier Notifier
	pub      realtime.Publisher
}

func NewService(repo Repository, profiles ProfileReader, notifier Notifier, pub realtime.Publisher) *Service {
	return &Service{repo: repo, profiles: profiles, notifier: notifier, pub: pub}
}

func (s *Service) Candidates(ctx context.Context, viewerID string, limit int) ([]profiles.Card, error) {
	if err := s.requireComplete(ctx, viewerID); err != nil {
		return nil, err
	}
	ids, err := s.repo.Candidates(ctx, viewerID, limit)
	if err != nil {
		return nil, err
	}
	cards, err := s.profiles.Cards(ctx, viewerID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]profiles.Card, 0, len(ids))
	for _, id := range ids {
		if card, ok := cards[id]; ok {
			out = append(out, card)
		}
	}
	return out, nil
}

func (s *Service) Swipe(ctx context.Context, swiperID, targetID, action string) (SwipeResponse, error) {
	if swiperID == targetID {
		return SwipeResponse{}, ErrSelfSwipe
	}
	if action != ActionLike && action != ActionPass {
		return SwipeResponse{}, apperrors.BadRequest("invalid_action", "action must be like or pass")
	}
	if err := s.requireComplete(ctx, swiperID); err != nil {
		return SwipeResponse{}, err
	}

	result, err := s.repo.RecordSwipe(ctx, swiperID, targetID, action)
	if err != nil {
		switch {
		case errors.Is(err, errRepoAlreadySwiped):
			return SwipeResponse{}, ErrAlreadySwiped
		case errors.Is(err, errRepoNotSwipeable):
			return SwipeResponse{}, ErrNotSwipeable
		}
		return SwipeResponse{}, err
	}
	if !result.Matched {
		return SwipeResponse{Matched: false}, nil
	}

	summaries, err := s.profiles.Summaries(ctx, []string{swiperID, targetID})
	if err != nil {
		return SwipeResponse{}, err
	}
	forSwiper := MatchInfo{ID: result.MatchID, CreatedAt: result.CreatedAt, User: summaries[targetID]}
	forTarget := MatchInfo{ID: result.MatchID, CreatedAt: result.CreatedAt, User: summaries[swiperID]}

	s.announceMatch(ctx, swiperID, forSwiper)
	s.announceMatch(ctx, targetID, forTarget)

	return SwipeResponse{Matched: true, Match: &forSwiper}, nil
}

func (s *Service) ResetPasses(ctx context.Context, userID string) (int, error) {
	return s.repo.ResetPasses(ctx, userID)
}

func (s *Service) announceMatch(ctx context.Context, userID string, info MatchInfo) {
	s.pub.Publish(userID, realtime.Event{Type: EventMatchNew, Data: info})
	s.notifier.Notify(ctx, notifications.Input{
		UserID: userID,
		Type:   notifications.TypeMatch,
		RefID:  info.ID,
		Title:  "It's a match!",
		Body:   "You and " + info.User.FirstName + " like each other. Say hello!",
		Data:   map[string]string{"matchId": info.ID, "userId": info.User.UserID},
	})
}

func (s *Service) requireComplete(ctx context.Context, userID string) error {
	complete, err := s.profiles.IsComplete(ctx, userID)
	if err != nil {
		return err
	}
	if !complete {
		return ErrProfileIncomplete
	}
	return nil
}
