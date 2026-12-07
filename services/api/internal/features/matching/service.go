package matching

import (
	"context"
	"log"
	"strings"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

type CardLoader interface {
	LoadCards(ctx context.Context, viewerID string, userIDs []string) ([]profiles.Card, error)
}

type Notifier interface {
	Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) error
}

type Publisher interface {
	Publish(userID string, event realtime.Event)
}

type Service struct {
	repo     Repository
	cards    CardLoader
	notifier Notifier
	pub      Publisher
}

func NewService(repo Repository, cards CardLoader, notifier Notifier, pub Publisher) *Service {
	return &Service{repo: repo, cards: cards, notifier: notifier, pub: pub}
}

// Discover returns the next batch of recommended profiles.
func (s *Service) Discover(ctx context.Context, userID string, limit int) ([]profiles.Card, error) {
	ready, err := s.repo.ViewerReady(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !ready {
		return nil, ErrProfileIncomplete
	}
	if err := s.repo.TouchActivity(ctx, userID); err != nil {
		log.Printf(`{"event":"touch_activity_failed","error":%q}`, err.Error())
	}
	ids, err := s.repo.Candidates(ctx, userID, limit)
	if err != nil {
		return nil, err
	}
	return s.cards.LoadCards(ctx, userID, ids)
}

func (s *Service) Swipe(ctx context.Context, userID, targetID, action string) (SwipeResult, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	if action != ActionLike && action != ActionPass {
		return SwipeResult{}, ErrInvalidAction
	}
	if userID == targetID {
		return SwipeResult{}, ErrSelfSwipe
	}
	ready, err := s.repo.ViewerReady(ctx, userID)
	if err != nil {
		return SwipeResult{}, err
	}
	if !ready {
		return SwipeResult{}, ErrProfileIncomplete
	}
	match, err := s.repo.Swipe(ctx, userID, targetID, action)
	if err != nil {
		return SwipeResult{}, err
	}
	if match == nil {
		return SwipeResult{Matched: false}, nil
	}

	result := SwipeResult{Matched: true, Match: match}
	if cards, err := s.cards.LoadCards(ctx, userID, []string{targetID}); err == nil && len(cards) == 1 {
		result.Card = &cards[0]
	}
	s.announceMatch(ctx, *match, userID, targetID)
	return result, nil
}

func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	m, err := s.repo.Unmatch(ctx, userID, matchID)
	if err != nil {
		return err
	}
	event := realtime.Event{"type": "unmatch", "matchId": m.ID, "conversationId": m.ConversationID}
	s.pub.Publish(userID, event)
	s.pub.Publish(m.OtherUserID, event)
	return nil
}

// announceMatch notifies both members. Failures are logged, never surfaced:
// the match itself is already committed.
func (s *Service) announceMatch(ctx context.Context, m Match, swiperID, targetID string) {
	names := map[string]string{}
	if cards, err := s.cards.LoadCards(ctx, swiperID, []string{swiperID, targetID}); err == nil {
		for _, c := range cards {
			names[c.UserID] = c.FirstName
		}
	}
	for _, pair := range [][2]string{{swiperID, targetID}, {targetID, swiperID}} {
		recipient, other := pair[0], pair[1]
		data := map[string]string{"matchId": m.ID, "conversationId": m.ConversationID, "userId": other}
		body := "Vous vous plaisez mutuellement. Lancez la conversation !"
		if name := names[other]; name != "" {
			body = "Vous et " + name + " vous plaisez mutuellement. Lancez la conversation !"
		}
		if err := s.notifier.Notify(ctx, recipient, notifications.TypeMatch, "Nouveau match", body, data); err != nil {
			log.Printf(`{"event":"match_notify_failed","error":%q}`, err.Error())
		}
		s.pub.Publish(recipient, realtime.Event{"type": "match", "matchId": m.ID, "conversationId": m.ConversationID, "userId": other})
	}
}
