package matching

import (
	"context"
	"errors"
	"log"
	"strings"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrInvalidAction  = httpx.BadRequest("invalid_action", "action must be like or pass")
	ErrInvalidTarget  = httpx.BadRequest("invalid_target", "invalid target user")
	ErrTargetNotFound = httpx.NotFound("profile_not_found", "profile not found")
	ErrAlreadySwiped  = httpx.Conflict("already_swiped", "you already responded to this profile")
	ErrMatchNotFound  = httpx.NotFound("match_not_found", "match not found")
	ErrProfileNeeded  = httpx.Conflict("profile_required", "complete your profile first")
)

type ProfileCards interface {
	PublicCards(ctx context.Context, viewerID string, userIDs []string) (map[string]profiles.PublicProfileResponse, error)
}

type Service struct {
	repo      Repository
	cards     ProfileCards
	notifier  notifications.Notifier
	publisher realtime.Publisher
}

func NewService(repo Repository, cards ProfileCards, notifier notifications.Notifier, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, cards: cards, notifier: notifier, publisher: publisher}
}

func (s *Service) Swipe(ctx context.Context, userID string, req SwipeRequest) (SwipeResponse, error) {
	action := strings.TrimSpace(req.Action)
	if action != ActionLike && action != ActionPass {
		return SwipeResponse{}, ErrInvalidAction
	}
	targetID := strings.ToLower(strings.TrimSpace(req.TargetUserID))
	if !httpx.IsUUID(targetID) || targetID == userID {
		return SwipeResponse{}, ErrInvalidTarget
	}

	ownCard, err := s.cards.PublicCards(ctx, userID, []string{userID})
	if err != nil {
		return SwipeResponse{}, err
	}
	if _, ok := ownCard[userID]; !ok {
		return SwipeResponse{}, ErrProfileNeeded
	}

	ok, err := s.repo.TargetSwipeable(ctx, userID, targetID)
	if err != nil {
		return SwipeResponse{}, err
	}
	if !ok {
		return SwipeResponse{}, ErrTargetNotFound
	}

	match, err := s.repo.RecordSwipe(ctx, userID, targetID, action)
	if err != nil {
		if errors.Is(err, errRepoAlreadySwiped) {
			return SwipeResponse{}, ErrAlreadySwiped
		}
		if errors.Is(err, errRepoBlocked) {
			return SwipeResponse{}, ErrTargetNotFound
		}
		return SwipeResponse{}, err
	}
	resp := SwipeResponse{Action: action}
	if match == nil {
		return resp, nil
	}

	cards, err := s.cards.PublicCards(ctx, userID, []string{userID, targetID})
	if err != nil {
		return SwipeResponse{}, err
	}
	forSwiper := toMatchResponse(*match, cards[targetID])
	forTarget := toMatchResponse(*match, cards[userID])
	resp.Match = &forSwiper

	// The other member learns about the match in real time and through a notification.
	s.publisher.Publish(targetID, "match.created", forTarget)
	if err := s.notifier.Notify(ctx, targetID, notifications.TypeMatch, "Nouveau match !",
		"Vous et "+cards[userID].FirstName+" vous plaisez mutuellement.",
		map[string]string{"matchId": match.ID, "userId": userID}); err != nil {
		log.Printf(`{"event":"notify_failed","type":"match","error":%q}`, err.Error())
	}
	if err := s.notifier.Notify(ctx, userID, notifications.TypeMatch, "Nouveau match !",
		"Vous et "+cards[targetID].FirstName+" vous plaisez mutuellement.",
		map[string]string{"matchId": match.ID, "userId": targetID}); err != nil {
		log.Printf(`{"event":"notify_failed","type":"match","error":%q}`, err.Error())
	}
	return resp, nil
}

// Unmatch ends a match for both members and deletes the conversation.
func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	match, err := s.repo.GetMatchForUser(ctx, matchID, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrMatchNotFound
		}
		return err
	}
	if err := s.repo.DeleteMatch(ctx, match.ID); err != nil {
		return err
	}
	payload := map[string]string{"matchId": match.ID}
	s.publisher.Publish(match.OtherUser(userID), "match.removed", payload)
	s.publisher.Publish(userID, "match.removed", payload)
	return nil
}

func toMatchResponse(m Match, other profiles.PublicProfileResponse) MatchResponse {
	var photo *string
	if len(other.Photos) > 0 {
		photo = &other.Photos[0].URL
	}
	return MatchResponse{
		ID:        m.ID,
		CreatedAt: m.CreatedAt,
		User:      MatchedUser{UserID: other.UserID, FirstName: other.FirstName, PhotoURL: photo},
	}
}
