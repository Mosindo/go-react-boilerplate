package matching

import (
	"context"
	"log"
	"strings"
	"time"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

const (
	defaultDiscoveryLimit = 10
	maxDiscoveryLimit     = 20
	// candidatePool bounds the rows ranked per request: discovery never loads
	// the whole user base.
	candidatePool = 100
)

type Service struct {
	repo          Repository
	profiles      *profiles.Service
	notifications *notifications.Service
	publisher     realtime.Publisher
	ranker        Ranker
	now           func() time.Time
}

func NewService(repo Repository, profileService *profiles.Service, notificationService *notifications.Service, publisher realtime.Publisher, ranker Ranker) *Service {
	return &Service{
		repo:          repo,
		profiles:      profileService,
		notifications: notificationService,
		publisher:     publisher,
		ranker:        ranker,
		now:           time.Now,
	}
}

// Discover returns the next ranked candidates. Profiles already liked or
// passed never come back because swipes are excluded in SQL.
func (s *Service) Discover(ctx context.Context, viewerID string, limit int) ([]profiles.PublicProfile, error) {
	if limit <= 0 || limit > maxDiscoveryLimit {
		limit = defaultDiscoveryLimit
	}
	ready, err := s.repo.ViewerReady(ctx, viewerID)
	if err != nil {
		return nil, err
	}
	if !ready {
		return nil, ErrProfileIncomplete
	}

	candidates, err := s.repo.Candidates(ctx, viewerID, candidatePool)
	if err != nil {
		return nil, err
	}
	ranked := s.ranker.Rank(candidates, s.now())
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	ids := make([]string, len(ranked))
	for i, c := range ranked {
		ids[i] = c.UserID
	}
	return s.profiles.Cards(ctx, viewerID, ids)
}

func (s *Service) Swipe(ctx context.Context, swiperID, targetID, action string) (SwipeResponse, error) {
	targetID = strings.ToLower(targetID)
	if targetID == swiperID {
		return SwipeResponse{}, ErrNotAvailable
	}
	ready, err := s.repo.ViewerReady(ctx, swiperID)
	if err != nil {
		return SwipeResponse{}, err
	}
	if !ready {
		return SwipeResponse{}, ErrProfileIncomplete
	}

	match, err := s.repo.Swipe(ctx, swiperID, targetID, action)
	if err != nil {
		return SwipeResponse{}, err
	}
	if match == nil {
		return SwipeResponse{Matched: false}, nil
	}

	mine, err := s.matchResponse(ctx, *match, swiperID)
	if err != nil {
		return SwipeResponse{}, err
	}
	s.announceMatch(ctx, *match, mine, swiperID, targetID)
	return SwipeResponse{Matched: true, Match: &mine}, nil
}

// announceMatch notifies both users (in-app notification + realtime event).
func (s *Service) announceMatch(ctx context.Context, match Match, swiperView MatchResponse, swiperID, targetID string) {
	theirs, err := s.matchResponse(ctx, match, targetID)
	if err != nil {
		log.Printf(`{"event":"match_announce_failed","match_id":%q,"error":%q}`, match.ID, err.Error())
		return
	}
	for _, side := range []struct {
		userID string
		view   MatchResponse
	}{{swiperID, swiperView}, {targetID, theirs}} {
		s.publisher.Publish(side.userID, realtime.Event{Type: realtime.EventMatchCreated, Data: side.view})
		s.notifications.Notify(ctx, side.userID, notifications.TypeMatch,
			"Nouveau match !",
			"Vous et "+side.view.Profile.FirstName+" vous êtes plu. Envoyez le premier message.",
			map[string]string{"matchId": match.ID, "conversationId": match.ConversationID, "userId": side.view.Profile.ID},
		)
	}
}

func (s *Service) matchResponse(ctx context.Context, match Match, viewerID string) (MatchResponse, error) {
	peerID := match.PeerOf(viewerID)
	cards, err := s.profiles.Cards(ctx, viewerID, []string{peerID})
	if err != nil {
		return MatchResponse{}, err
	}
	resp := MatchResponse{ID: match.ID, ConversationID: match.ConversationID, CreatedAt: match.CreatedAt}
	if len(cards) == 1 {
		resp.Profile = cards[0]
	}
	return resp, nil
}

func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	match, err := s.repo.Unmatch(ctx, userID, matchID)
	if err != nil {
		return err
	}
	s.publisher.Publish(match.PeerOf(userID), realtime.Event{
		Type: realtime.EventMatchRemoved,
		Data: map[string]string{"matchId": match.ID, "conversationId": match.ConversationID, "userId": userID},
	})
	return nil
}
