package matching

import (
	"context"
	"errors"
	"log"
	"time"

	"example.com/api/internal/features/profiles"
	apperr "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/realtime"
)

const candidatePool = 100

var (
	ErrProfileIncomplete = apperr.Forbidden("profile_incomplete", "complétez votre profil (infos, préférences et au moins une photo) pour découvrir des profils")
	ErrNotEligible       = apperr.NotFound("profile_unavailable", "ce profil n'est plus disponible")
	ErrAlreadySwiped     = apperr.Conflict("already_swiped", "vous avez déjà répondu à ce profil")
	ErrSelfSwipe         = apperr.BadRequest("self_swipe", "action impossible sur votre propre profil")
	ErrMatchNotFound     = apperr.NotFound("match_not_found", "match introuvable")
)

type CardBuilder interface {
	BuildPublic(ctx context.Context, cards []profiles.Card) ([]profiles.PublicProfile, error)
	Public(ctx context.Context, viewerID, targetID string) (profiles.PublicProfile, error)
}

type Notifier interface {
	NotifyMatch(ctx context.Context, userID, actorID, actorName, conversationID string)
}

type Service struct {
	repo      Repository
	cards     CardBuilder
	ranker    Ranker
	notifier  Notifier
	publisher realtime.Publisher
	now       func() time.Time
}

func NewService(repo Repository, cards CardBuilder, ranker Ranker, notifier Notifier, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, cards: cards, ranker: ranker, notifier: notifier, publisher: publisher, now: time.Now}
}

// Discover returns up to limit ranked profiles the user has not answered yet.
func (s *Service) Discover(ctx context.Context, userID string, limit int) ([]profiles.PublicProfile, error) {
	ready, err := s.repo.IsReady(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !ready {
		return nil, ErrProfileIncomplete
	}
	candidates, err := s.repo.Candidates(ctx, userID, candidatePool)
	if err != nil {
		return nil, err
	}
	ranked := s.ranker.Rank(candidates, s.now())
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	cards := make([]profiles.Card, len(ranked))
	for i, c := range ranked {
		cards[i] = c.Card
	}
	return s.cards.BuildPublic(ctx, cards)
}

func (s *Service) Like(ctx context.Context, userID, targetID string) (SwipeResponse, error) {
	return s.swipe(ctx, userID, targetID, ActionLike)
}

func (s *Service) Pass(ctx context.Context, userID, targetID string) error {
	_, err := s.swipe(ctx, userID, targetID, ActionPass)
	return err
}

func (s *Service) swipe(ctx context.Context, userID, targetID, action string) (SwipeResponse, error) {
	if userID == targetID {
		return SwipeResponse{}, ErrSelfSwipe
	}
	ready, err := s.repo.IsReady(ctx, userID)
	if err != nil {
		return SwipeResponse{}, err
	}
	if !ready {
		return SwipeResponse{}, ErrProfileIncomplete
	}
	outcome, err := s.repo.Swipe(ctx, userID, targetID, action)
	switch {
	case errors.Is(err, ErrRepositoryNotEligible):
		return SwipeResponse{}, ErrNotEligible
	case errors.Is(err, ErrRepositoryDuplicate):
		return SwipeResponse{}, ErrAlreadySwiped
	case err != nil:
		return SwipeResponse{}, err
	}
	if !outcome.Matched {
		return SwipeResponse{Matched: false}, nil
	}

	mine, err := s.matchInfo(ctx, userID, targetID, outcome)
	if err != nil {
		return SwipeResponse{}, err
	}
	theirs, err := s.matchInfo(ctx, targetID, userID, outcome)
	if err != nil {
		log.Printf(`{"event":"match_info_error","error":%q}`, err.Error())
	} else {
		s.publisher.Publish(targetID, realtime.Event{Type: realtime.EventMatchCreated, Data: theirs})
	}
	s.publisher.Publish(userID, realtime.Event{Type: realtime.EventMatchCreated, Data: mine})

	myName, _ := s.repo.FirstName(ctx, userID)
	s.notifier.NotifyMatch(ctx, userID, targetID, mine.Profile.FirstName, outcome.ConversationID)
	s.notifier.NotifyMatch(ctx, targetID, userID, myName, outcome.ConversationID)

	return SwipeResponse{Matched: true, Match: &mine}, nil
}

func (s *Service) matchInfo(ctx context.Context, viewerID, otherID string, o SwipeOutcome) (MatchInfo, error) {
	profile, err := s.cards.Public(ctx, viewerID, otherID)
	if err != nil {
		return MatchInfo{}, err
	}
	return MatchInfo{MatchID: o.MatchID, ConversationID: o.ConversationID, Profile: profile, CreatedAt: o.CreatedAt}, nil
}

// Unmatch removes the match and its conversation for both members.
func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	other, err := s.repo.Unmatch(ctx, userID, matchID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrMatchNotFound
		}
		return err
	}
	payload := map[string]string{"matchId": matchID}
	s.publisher.Publish(other, realtime.Event{Type: realtime.EventMatchRemoved, Data: payload})
	s.publisher.Publish(userID, realtime.Event{Type: realtime.EventMatchRemoved, Data: payload})
	return nil
}
