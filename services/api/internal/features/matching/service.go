package matching

import (
	"context"
	"log"
	"time"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

// Notifier persists an in-app notification (and pushes it in real time).
type Notifier interface {
	Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) error
}

type Service struct {
	repo      Repository
	profiles  *profiles.Service
	ranker    Ranker
	notifier  Notifier
	publisher realtime.Publisher
	now       func() time.Time
}

func NewService(repo Repository, profileService *profiles.Service, ranker Ranker, notifier Notifier, publisher realtime.Publisher) *Service {
	if ranker == nil {
		ranker = DefaultRanker{}
	}
	return &Service{repo: repo, profiles: profileService, ranker: ranker, notifier: notifier, publisher: publisher, now: time.Now}
}

// Deck returns the next profiles to review. Profiles already liked or passed,
// blocked members and incompatible preferences never come back.
func (s *Service) Deck(ctx context.Context, userID string, limit int) ([]profiles.Card, error) {
	if limit <= 0 || limit > maxDeckSize {
		limit = defaultDeckSize
	}
	seeker, err := s.repo.LoadSeeker(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !seeker.HasPhoto {
		return nil, ErrProfileIncomplete
	}
	if err := s.profiles.TouchActivity(ctx, userID); err != nil {
		log.Printf(`{"event":"touch_activity_failed","error":%q}`, err.Error())
	}

	now := s.now()
	pool, err := s.repo.Candidates(ctx, seeker, now, s.profiles.IncludeDemo(), candidatePool)
	if err != nil {
		return nil, err
	}
	ranked := s.ranker.Rank(pool, now)
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	ids := make([]string, len(ranked))
	for i, c := range ranked {
		ids[i] = c.UserID
	}
	return s.profiles.Cards(ctx, userID, ids)
}

func (s *Service) Like(ctx context.Context, userID, targetID string) (SwipeResponse, error) {
	return s.swipe(ctx, userID, targetID, DirectionLike)
}

func (s *Service) Pass(ctx context.Context, userID, targetID string) (SwipeResponse, error) {
	return s.swipe(ctx, userID, targetID, DirectionPass)
}

func (s *Service) swipe(ctx context.Context, userID, targetID, direction string) (SwipeResponse, error) {
	if userID == targetID {
		return SwipeResponse{}, ErrTargetUnavailable
	}
	seeker, err := s.repo.LoadSeeker(ctx, userID)
	if err != nil {
		return SwipeResponse{}, err
	}
	if !seeker.HasPhoto {
		return SwipeResponse{}, ErrProfileIncomplete
	}

	result, err := s.repo.Swipe(ctx, userID, targetID, direction)
	if err != nil {
		return SwipeResponse{}, err
	}
	if !result.Matched {
		return SwipeResponse{Matched: false}, nil
	}

	createdAt, err := s.repo.MatchCreatedAt(ctx, result.MatchID)
	if err != nil {
		return SwipeResponse{}, err
	}
	cards, err := s.profiles.Cards(ctx, userID, []string{targetID})
	if err != nil {
		return SwipeResponse{}, err
	}
	otherCards, err := s.profiles.Cards(ctx, targetID, []string{userID})
	if err != nil {
		return SwipeResponse{}, err
	}

	var mine *MatchResponse
	if len(cards) == 1 {
		mine = &MatchResponse{ID: result.MatchID, ConversationID: result.ConversationID, CreatedAt: createdAt, Profile: cards[0]}
		s.announce(ctx, userID, *mine)
	}
	if len(otherCards) == 1 {
		s.announce(ctx, targetID, MatchResponse{ID: result.MatchID, ConversationID: result.ConversationID, CreatedAt: createdAt, Profile: otherCards[0]})
	}
	return SwipeResponse{Matched: true, Match: mine}, nil
}

func (s *Service) announce(ctx context.Context, userID string, match MatchResponse) {
	s.publisher.Publish(userID, realtime.Event{Type: "match.new", Data: match})
	if s.notifier == nil {
		return
	}
	err := s.notifier.Notify(ctx, userID, "match", "Nouveau match !",
		"Vous et "+match.Profile.FirstName+" vous plaisez mutuellement. Lancez la conversation.",
		map[string]string{"matchId": match.ID, "conversationId": match.ConversationID, "userId": match.Profile.UserID})
	if err != nil {
		log.Printf(`{"event":"match_notification_failed","error":%q}`, err.Error())
	}
}

// Unmatch ends a match for both members and deletes the conversation.
func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	otherID, err := s.repo.DeleteMatch(ctx, userID, matchID)
	if err != nil {
		return err
	}
	event := realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": matchID}}
	s.publisher.Publish(otherID, event)
	s.publisher.Publish(userID, event)
	return nil
}
