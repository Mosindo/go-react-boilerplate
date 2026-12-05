package matching

import (
	"context"
	"errors"
	"log"
	"strings"

	"example.com/api/internal/features/profiles"
	platformerrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrProfileIncomplete = platformerrors.Forbidden("profile_incomplete", "complete your profile (details, preferences and a photo) first")
	ErrSelfSwipe         = platformerrors.Invalid("self_swipe", "you cannot swipe on yourself")
	ErrTargetUnavailable = platformerrors.NotFound("profile_unavailable", "this profile is no longer available")
	ErrAlreadySwiped     = platformerrors.Conflict("already_swiped", "you already answered this profile")
	ErrMatchNotFound     = platformerrors.NotFound("match_not_found", "match not found")
)

type ProfileService interface {
	IsComplete(ctx context.Context, userID string) (bool, error)
	Cards(ctx context.Context, viewerID string, userIDs []string) (map[string]profiles.Card, error)
}

type Notifier interface {
	NotifyMatch(ctx context.Context, userID, matchID, conversationID, otherFirstName string)
}

type Service struct {
	repo      Repository
	profiles  ProfileService
	notifier  Notifier
	publisher realtime.Publisher
}

func NewService(repo Repository, profileService ProfileService, notifier Notifier, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, profiles: profileService, notifier: notifier, publisher: publisher}
}

func (s *Service) Swipe(ctx context.Context, swiperID string, in SwipeInput) (SwipeResponse, error) {
	targetID := strings.ToLower(in.TargetUserID)
	if targetID == swiperID {
		return SwipeResponse{}, ErrSelfSwipe
	}
	if in.Action != ActionLike && in.Action != ActionPass {
		return SwipeResponse{}, platformerrors.Invalid("invalid_action", "action must be like or pass")
	}
	complete, err := s.profiles.IsComplete(ctx, swiperID)
	if err != nil {
		return SwipeResponse{}, err
	}
	if !complete {
		return SwipeResponse{}, ErrProfileIncomplete
	}

	created, err := s.repo.Swipe(ctx, swiperID, targetID, in.Action)
	switch {
	case errors.Is(err, errRepoTargetUnavailable):
		return SwipeResponse{}, ErrTargetUnavailable
	case errors.Is(err, errRepoAlreadySwiped):
		return SwipeResponse{}, ErrAlreadySwiped
	case err != nil:
		return SwipeResponse{}, err
	case created == nil:
		return SwipeResponse{Matched: false}, nil
	}

	match, err := s.announceMatch(ctx, swiperID, targetID, *created)
	if err != nil {
		// The match exists in the database; the client will see it in its
		// conversation list even if the enrichment below failed.
		log.Printf(`{"event":"match_announce_failed","error":%q}`, err.Error())
		return SwipeResponse{Matched: true, Match: &Match{ID: created.MatchID, ConversationID: created.ConversationID}}, nil
	}
	return SwipeResponse{Matched: true, Match: &match}, nil
}

// announceMatch notifies both members (stored notification + realtime event).
func (s *Service) announceMatch(ctx context.Context, swiperID, targetID string, created createdMatch) (Match, error) {
	forSwiper, err := s.profiles.Cards(ctx, swiperID, []string{targetID})
	if err != nil {
		return Match{}, err
	}
	forTarget, err := s.profiles.Cards(ctx, targetID, []string{swiperID})
	if err != nil {
		return Match{}, err
	}
	swiperMatch := Match{ID: created.MatchID, ConversationID: created.ConversationID, User: forSwiper[targetID]}
	targetMatch := Match{ID: created.MatchID, ConversationID: created.ConversationID, User: forTarget[swiperID]}

	s.publisher.Publish(swiperID, realtime.Event{Type: "match.new", Data: swiperMatch})
	s.publisher.Publish(targetID, realtime.Event{Type: "match.new", Data: targetMatch})
	s.notifier.NotifyMatch(ctx, swiperID, created.MatchID, created.ConversationID, swiperMatch.User.FirstName)
	s.notifier.NotifyMatch(ctx, targetID, created.MatchID, created.ConversationID, targetMatch.User.FirstName)
	return swiperMatch, nil
}

func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	otherID, err := s.repo.Unmatch(ctx, userID, matchID)
	if errors.Is(err, errRepoNotFound) {
		return ErrMatchNotFound
	}
	if err != nil {
		return err
	}
	event := realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": matchID}}
	s.publisher.Publish(userID, event)
	s.publisher.Publish(otherID, event)
	return nil
}
