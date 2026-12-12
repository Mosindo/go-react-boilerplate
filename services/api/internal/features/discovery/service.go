package discovery

import (
	"context"
	"time"

	"example.com/api/internal/features/chat"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

type Service struct {
	repo      Repository
	profiles  *profiles.Service
	chat      *chat.Service
	ranker    Ranker
	publisher realtime.Publisher
	now       func() time.Time
}

func NewService(repo Repository, profileService *profiles.Service, chatService *chat.Service, ranker Ranker, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, profiles: profileService, chat: chatService, ranker: ranker, publisher: publisher, now: time.Now}
}

// Feed returns the next profiles to review, best first.
func (s *Service) Feed(ctx context.Context, viewerID string, limit int) ([]profiles.PublicProfile, error) {
	completed, err := s.repo.ProfileCompleted(ctx, viewerID)
	if err != nil {
		return nil, err
	}
	if !completed {
		return nil, ErrProfileIncomplete
	}
	if err := s.repo.TouchActivity(ctx, viewerID); err != nil {
		return nil, err
	}
	candidates, maxDistance, err := s.repo.Candidates(ctx, viewerID, candidatePool)
	if err != nil {
		return nil, err
	}
	ranked := s.ranker.Rank(candidates, maxDistance, s.now())
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	ids := make([]string, 0, len(ranked))
	for _, c := range ranked {
		ids = append(ids, c.UserID)
	}
	return s.profiles.PublicProfiles(ctx, viewerID, ids)
}

// Swipe records the decision and returns the match when it is mutual.
func (s *Service) Swipe(ctx context.Context, viewerID, targetID, action string) (SwipeResponse, error) {
	if viewerID == targetID {
		return SwipeResponse{}, ErrTargetNotFound
	}
	completed, err := s.repo.ProfileCompleted(ctx, viewerID)
	if err != nil {
		return SwipeResponse{}, err
	}
	if !completed {
		return SwipeResponse{}, ErrProfileIncomplete
	}
	result, err := s.repo.Swipe(ctx, viewerID, targetID, action)
	if err != nil {
		return SwipeResponse{}, err
	}
	if result.MatchID == "" {
		return SwipeResponse{Matched: false}, nil
	}

	mine, err := s.chat.GetMatch(ctx, viewerID, result.MatchID)
	if err != nil {
		return SwipeResponse{}, err
	}
	if theirs, err := s.chat.GetMatch(ctx, targetID, result.MatchID); err == nil {
		s.publisher.Publish(ctx, []string{targetID}, chat.EventMatchCreated, theirs)
	}
	for _, n := range result.Notifications {
		s.publisher.Publish(ctx, []string{n.UserID}, chat.EventNotification, n)
	}
	return SwipeResponse{Matched: true, Match: &mine}, nil
}
