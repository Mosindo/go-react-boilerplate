package discovery

import (
	"context"
	"time"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

// ProfileLoader batch-loads public profiles (see profiles.Service).
type ProfileLoader interface {
	PublicProfiles(ctx context.Context, viewerID string, ids []string) (map[string]profiles.PublicProfile, error)
}

// Notifier stores and pushes in-app notifications.
type Notifier interface {
	Notify(ctx context.Context, userID, kind, title, body string, data map[string]string)
}

type Service struct {
	repo      Repository
	profiles  ProfileLoader
	notifier  Notifier
	publisher realtime.Publisher
}

func NewService(repo Repository, loader ProfileLoader, notifier Notifier, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, profiles: loader, notifier: notifier, publisher: publisher}
}

func (s *Service) requireComplete(ctx context.Context, userID string) (viewerState, error) {
	state, err := s.repo.ViewerState(ctx, userID)
	if err != nil {
		return viewerState{}, err
	}
	if !state.HasProfile || !state.HasPreferences || state.PhotoCount == 0 {
		return viewerState{}, ErrProfileIncomplete
	}
	return state, nil
}

func (s *Service) Discover(ctx context.Context, viewerID string, exclude []string, limit int) ([]profiles.PublicProfile, error) {
	if _, err := s.requireComplete(ctx, viewerID); err != nil {
		return nil, err
	}
	ids, err := s.repo.Candidates(ctx, viewerID, exclude, limit)
	if err != nil {
		return nil, err
	}
	loaded, err := s.profiles.PublicProfiles(ctx, viewerID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]profiles.PublicProfile, 0, len(ids))
	for _, id := range ids {
		if p, ok := loaded[id]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

func (s *Service) Swipe(ctx context.Context, swiperID, targetID, direction string) (SwipeResponse, error) {
	if swiperID == targetID {
		return SwipeResponse{}, ErrSelfSwipe
	}
	viewer, err := s.requireComplete(ctx, swiperID)
	if err != nil {
		return SwipeResponse{}, err
	}
	outcome, err := s.repo.Swipe(ctx, swiperID, targetID, direction)
	if err != nil {
		return SwipeResponse{}, err
	}

	res := SwipeResponse{Direction: direction}
	if direction != DirectionLike {
		return res, nil
	}

	if outcome.MatchID == "" {
		// Let the target know someone is interested, unless they already
		// passed on the swiper. Identity is revealed in the Likes tab.
		if outcome.ReverseDirection == "" {
			s.notifier.Notify(ctx, targetID, notifications.TypeLike,
				"Quelqu'un vous a liké", "Ouvrez l'onglet Likes pour découvrir qui.", map[string]string{})
		}
		return res, nil
	}

	loaded, err := s.profiles.PublicProfiles(ctx, swiperID, []string{targetID})
	if err != nil {
		return SwipeResponse{}, err
	}
	res.Matched = true
	res.Match = &MatchCreated{ID: outcome.MatchID, User: loaded[targetID], CreatedAt: outcome.MatchCreatedAt}

	// Tell the other member in real time, with the swiper's public profile.
	forTarget, err := s.profiles.PublicProfiles(ctx, targetID, []string{swiperID})
	if err == nil {
		s.publisher.Publish(targetID, realtime.Event{Type: "match.created", Data: MatchCreated{
			ID: outcome.MatchID, User: forTarget[swiperID], CreatedAt: outcome.MatchCreatedAt,
		}})
	}
	data := map[string]string{"matchId": outcome.MatchID}
	s.notifier.Notify(ctx, targetID, notifications.TypeMatch, "Nouveau match !",
		"Vous et "+viewer.FirstName+" vous plaisez mutuellement.", data)
	s.notifier.Notify(ctx, swiperID, notifications.TypeMatch, "Nouveau match !",
		"Vous et "+res.Match.User.FirstName+" vous plaisez mutuellement.", data)
	return res, nil
}

func (s *Service) ReceivedLikes(ctx context.Context, userID string, before *time.Time, limit int) (LikesResponse, error) {
	rows, err := s.repo.ReceivedLikes(ctx, userID, before, limit)
	if err != nil {
		return LikesResponse{}, err
	}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.UserID)
	}
	loaded, err := s.profiles.PublicProfiles(ctx, userID, ids)
	if err != nil {
		return LikesResponse{}, err
	}
	likes := make([]ReceivedLike, 0, len(rows))
	for _, r := range rows {
		if p, ok := loaded[r.UserID]; ok {
			likes = append(likes, ReceivedLike{Profile: p, LikedAt: r.LikedAt})
		}
	}
	var next *string
	if len(rows) == limit {
		cursor := rows[len(rows)-1].LikedAt.UTC().Format(time.RFC3339Nano)
		next = &cursor
	}
	return LikesResponse{Likes: likes, NextCursor: next}, nil
}
