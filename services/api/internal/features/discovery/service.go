package discovery

import (
	"context"
	"errors"
	"log"
	"time"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/realtime"
)

const candidatePool = 200

var (
	ErrProfileRequired = apperr.Forbidden("profile_required", "complete your profile before discovering members")
	ErrSelfSwipe       = apperr.Invalid("self_swipe", "you cannot swipe yourself")
	ErrTargetNotFound  = apperr.NotFound("profile_not_found", "profile not found")
)

// Notifier is the subset of the notifications service used here.
type Notifier interface {
	Notify(ctx context.Context, userID, typ, title, body string, data map[string]string)
}

type Service struct {
	repo     Repository
	profiles *profiles.Service
	ranker   Ranker
	notifier Notifier
	pub      realtime.Publisher
	showDemo bool
	now      func() time.Time
}

func NewService(repo Repository, profileSvc *profiles.Service, ranker Ranker, notifier Notifier, pub realtime.Publisher, showDemo bool) *Service {
	return &Service{repo: repo, profiles: profileSvc, ranker: ranker, notifier: notifier, pub: pub, showDemo: showDemo, now: time.Now}
}

func (s *Service) viewer(ctx context.Context, userID string) (Viewer, error) {
	v, err := s.repo.Viewer(ctx, userID)
	if errors.Is(err, errRepoNoProfile) {
		return Viewer{}, ErrProfileRequired
	}
	return v, err
}

func (s *Service) Discover(ctx context.Context, userID string, limit int) (DiscoverResponse, error) {
	v, err := s.viewer(ctx, userID)
	if err != nil {
		return DiscoverResponse{}, err
	}
	if !v.HasPhoto {
		return DiscoverResponse{Profiles: []DiscoverProfile{}, Reason: "photo_required"}, nil
	}
	if err := s.repo.TouchActivity(ctx, userID); err != nil {
		log.Printf(`{"event":"touch_activity_failed","error":%q}`, err.Error())
	}

	now := s.now()
	oldest, youngest := profiles.BirthdateBounds(v.AgeMin, v.AgeMax, now)
	candidates, err := s.repo.Candidates(ctx, v, oldest, youngest, profiles.Age(v.Birthdate, now), candidatePool, s.showDemo)
	if err != nil {
		return DiscoverResponse{}, err
	}
	ranked := s.ranker.Rank(userID, v.MaxDistanceKm, candidates, now)
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}

	ids := make([]string, len(ranked))
	byID := make(map[string]Candidate, len(ranked))
	for i, c := range ranked {
		ids[i] = c.UserID
		byID[c.UserID] = c
	}
	hydrated, err := s.profiles.PublicProfiles(ctx, userID, ids)
	if err != nil {
		return DiscoverResponse{}, err
	}
	out := make([]DiscoverProfile, 0, len(hydrated))
	for _, p := range hydrated {
		c := byID[p.UserID]
		out = append(out, DiscoverProfile{PublicProfile: p, LikedYou: c.LikedViewer, SharedInterests: c.SharedInterests})
	}
	res := DiscoverResponse{Profiles: out}
	if len(out) == 0 {
		res.Reason = "no_more_profiles"
	}
	return res, nil
}

func (s *Service) Swipe(ctx context.Context, userID, targetID, action string) (SwipeResponse, error) {
	if userID == targetID {
		return SwipeResponse{}, ErrSelfSwipe
	}
	v, err := s.viewer(ctx, userID)
	if err != nil {
		return SwipeResponse{}, err
	}
	if action == ActionLike {
		now := s.now()
		oldest, youngest := profiles.BirthdateBounds(v.AgeMin, v.AgeMax, now)
		ok, err := s.repo.CanLike(ctx, v, targetID, oldest, youngest, profiles.Age(v.Birthdate, now), s.showDemo)
		if err != nil {
			return SwipeResponse{}, err
		}
		if !ok {
			return SwipeResponse{}, ErrTargetNotFound
		}
	}

	outcome, err := s.repo.Swipe(ctx, userID, targetID, action)
	if err != nil {
		var pgFK interface{ SQLState() string }
		if errors.As(err, &pgFK) && pgFK.SQLState() == "23503" {
			return SwipeResponse{}, ErrTargetNotFound
		}
		return SwipeResponse{}, err
	}

	if outcome.MatchID == "" {
		if outcome.NewLike {
			s.notifier.Notify(ctx, targetID, notifications.TypeLike,
				"Quelqu'un vous a liké", "Découvrez qui dans l'onglet Likes.", map[string]string{})
		}
		return SwipeResponse{Matched: false}, nil
	}

	pair, err := s.profiles.PublicProfiles(ctx, userID, []string{targetID, userID})
	if err != nil {
		return SwipeResponse{}, err
	}
	var target, self *profiles.PublicProfile
	for i := range pair {
		switch pair[i].UserID {
		case targetID:
			target = &pair[i]
		case userID:
			self = &pair[i]
		}
	}
	if target == nil || self == nil {
		return SwipeResponse{}, ErrTargetNotFound
	}

	if outcome.NewMatch {
		s.announceMatch(ctx, outcome.MatchID, userID, *target)
		// The other member sees the viewer's profile with distance computed
		// from their side.
		if mirrored, err := s.profiles.PublicProfiles(ctx, targetID, []string{userID}); err == nil && len(mirrored) == 1 {
			s.announceMatch(ctx, outcome.MatchID, targetID, mirrored[0])
		}
	}
	return SwipeResponse{Matched: true, Match: &MatchSummary{ID: outcome.MatchID, Profile: *target}}, nil
}

func (s *Service) announceMatch(ctx context.Context, matchID, recipientID string, other profiles.PublicProfile) {
	s.notifier.Notify(ctx, recipientID, notifications.TypeMatch,
		"Nouveau match avec "+other.FirstName, "Vous vous plaisez mutuellement. Envoyez le premier message !",
		map[string]string{"matchId": matchID, "userId": other.UserID})
	s.pub.Publish(recipientID, realtime.Event{Type: "match.new", Data: MatchSummary{ID: matchID, Profile: other}})
}

func (s *Service) LikesReceived(ctx context.Context, userID string, limit, offset int) (LikesResponse, error) {
	rows, err := s.repo.LikesReceived(ctx, userID, limit, offset, s.showDemo)
	if err != nil {
		return LikesResponse{}, err
	}
	ids := make([]string, len(rows))
	likedAt := make(map[string]time.Time, len(rows))
	for i, r := range rows {
		ids[i] = r.UserID
		likedAt[r.UserID] = r.LikedAt
	}
	hydrated, err := s.profiles.PublicProfiles(ctx, userID, ids)
	if err != nil {
		return LikesResponse{}, err
	}
	out := make([]LikeReceived, 0, len(hydrated))
	for _, p := range hydrated {
		out = append(out, LikeReceived{PublicProfile: p, LikedAt: likedAt[p.UserID]})
	}
	return LikesResponse{Likes: out}, nil
}

func (s *Service) ResetPasses(ctx context.Context, userID string) (int64, error) {
	return s.repo.ResetPasses(ctx, userID)
}
