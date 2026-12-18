package matching

import (
	"context"
	"errors"
	"log"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

// CardProvider builds public profile cards (implemented by profiles.Service).
type CardProvider interface {
	Cards(ctx context.Context, viewerID string, userIDs []string) ([]profiles.Card, error)
}

// Notifier stores and pushes in-app notifications (notifications.Service).
type Notifier interface {
	Notify(ctx context.Context, userID, kind, title, body string, data map[string]string)
}

type Service struct {
	repo      Repository
	cards     CardProvider
	notifier  Notifier
	publisher realtime.Publisher
}

func NewService(repo Repository, cards CardProvider, notifier Notifier, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, cards: cards, notifier: notifier, publisher: publisher}
}

func (s *Service) Discover(ctx context.Context, userID string, limit int) ([]profiles.Card, error) {
	if limit <= 0 || limit > MaxDiscoveryLimit {
		limit = DefaultDiscoveryLimit
	}
	complete, err := s.repo.ProfileComplete(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !complete {
		return nil, ErrProfileIncomplete
	}
	ids, err := s.repo.Candidates(ctx, userID, limit)
	if err != nil {
		return nil, err
	}
	return s.cards.Cards(ctx, userID, ids)
}

func (s *Service) Swipe(ctx context.Context, userID, targetID, action string) (SwipeResponse, error) {
	if userID == targetID {
		return SwipeResponse{}, ErrSelfSwipe
	}
	if action != ActionLike && action != ActionPass {
		return SwipeResponse{}, errors.New("invalid action")
	}
	complete, err := s.repo.ProfileComplete(ctx, userID)
	if err != nil {
		return SwipeResponse{}, err
	}
	if !complete {
		return SwipeResponse{}, ErrProfileIncomplete
	}

	outcome, err := s.repo.Swipe(ctx, userID, targetID, action)
	if err != nil {
		return SwipeResponse{}, err
	}
	resp := SwipeResponse{Action: action, Matched: outcome.Matched}
	if !outcome.Matched {
		return resp, nil
	}

	pair, err := s.cards.Cards(ctx, userID, []string{targetID, userID})
	if err != nil || len(pair) != 2 {
		// The match is committed; card hydration failures must not hide it.
		log.Printf(`{"event":"match_card_failed","match_id":%q}`, outcome.MatchID)
		resp.Match = &MatchInfo{ID: outcome.MatchID, User: profiles.Card{UserID: targetID}, CreatedAt: outcome.CreatedAt}
		return resp, nil
	}
	target, me := pair[0], pair[1]
	resp.Match = &MatchInfo{ID: outcome.MatchID, User: target, CreatedAt: outcome.CreatedAt}

	// The other member sees the match from their own point of view (distance
	// computed from their location).
	if otherView, err := s.cards.Cards(ctx, targetID, []string{userID}); err == nil && len(otherView) == 1 {
		me = otherView[0]
	}
	s.announceMatch(ctx, userID, MatchInfo{ID: outcome.MatchID, User: target, CreatedAt: outcome.CreatedAt}, false)
	s.announceMatch(ctx, targetID, MatchInfo{ID: outcome.MatchID, User: me, CreatedAt: outcome.CreatedAt}, true)
	return resp, nil
}

func (s *Service) announceMatch(ctx context.Context, recipientID string, match MatchInfo, notify bool) {
	if s.publisher != nil {
		s.publisher.Publish(recipientID, realtime.Event{Type: "match.created", Data: match})
	}
	if notify && s.notifier != nil {
		s.notifier.Notify(ctx, recipientID, "match", "Nouveau match",
			"Vous et "+match.User.FirstName+" vous êtes plu. Lancez la conversation !",
			map[string]string{"userId": match.User.UserID, "matchId": match.ID})
	}
}

// EndMatch is used by "unmatch" and by blocking.
func (s *Service) EndMatch(ctx context.Context, userID, otherID string) error {
	if err := s.repo.EndMatch(ctx, userID, otherID); err != nil {
		return err
	}
	if s.publisher != nil {
		s.publisher.Publish(otherID, realtime.Event{Type: "match.ended", Data: map[string]string{"userId": userID}})
		s.publisher.Publish(userID, realtime.Event{Type: "match.ended", Data: map[string]string{"userId": otherID}})
	}
	return nil
}
