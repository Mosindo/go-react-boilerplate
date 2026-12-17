package matches

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrCannotSwipeSelf   = httpx.NewError(http.StatusBadRequest, "invalid_target", "you cannot swipe on yourself")
	ErrTargetUnavailable = httpx.NewError(http.StatusNotFound, "profile_not_found", "this profile is no longer available")
	ErrProfileIncomplete = httpx.NewError(http.StatusConflict, "profile_incomplete", "complete your profile before liking someone")
	ErrAlreadySwiped     = httpx.NewError(http.StatusConflict, "already_swiped", "you already responded to this profile")
	ErrMatchNotFound     = httpx.NewError(http.StatusNotFound, "match_not_found", "match not found")
)

type Notifier interface {
	Notify(ctx context.Context, n notifications.NewNotification)
	ForgetUser(ctx context.Context, userID, otherUserID string)
}

type ProfileSummaries interface {
	Summaries(ctx context.Context, viewerID string, ids []string) (map[string]profiles.Summary, error)
}

type Service struct {
	repo     Repository
	profiles ProfileSummaries
	notifier Notifier
	pub      realtime.Publisher
}

func NewService(repo Repository, profiles ProfileSummaries, notifier Notifier, pub realtime.Publisher) *Service {
	return &Service{repo: repo, profiles: profiles, notifier: notifier, pub: pub}
}

func (s *Service) Swipe(ctx context.Context, actorID string, req SwipeRequest) (SwipeResponse, error) {
	targetID := strings.ToLower(strings.TrimSpace(req.TargetUserID))
	if targetID == actorID {
		return SwipeResponse{}, ErrCannotSwipeSelf
	}
	outcome, err := s.repo.Swipe(ctx, actorID, targetID, req.Action)
	if err != nil {
		switch {
		case errors.Is(err, ErrRepositoryTargetUnavailable):
			return SwipeResponse{}, ErrTargetUnavailable
		case errors.Is(err, ErrRepositoryActorIncomplete):
			return SwipeResponse{}, ErrProfileIncomplete
		case errors.Is(err, ErrRepositoryAlreadySwiped):
			return SwipeResponse{}, ErrAlreadySwiped
		}
		return SwipeResponse{}, err
	}

	if !outcome.Matched {
		if req.Action == ActionLike {
			s.notifier.Notify(ctx, notifications.NewNotification{
				UserID: targetID, Type: notifications.TypeLike,
				Title: "Quelqu'un t'a liké", Body: "Continue à découvrir des profils pour peut-être matcher.",
				Data: map[string]string{"kind": "like"}, DedupeKey: "kind",
			})
		}
		return SwipeResponse{Matched: false}, nil
	}

	summaries, err := s.profiles.Summaries(ctx, actorID, []string{actorID, targetID})
	if err != nil {
		// The match exists; failing to build the payload must not hide it.
		log.Printf(`{"event":"match_summary_failed","error":%q}`, err.Error())
		summaries = map[string]profiles.Summary{}
	}
	actor, target := summaries[actorID], summaries[targetID]

	s.announceMatch(ctx, actorID, target, outcome)
	s.announceMatch(ctx, targetID, actor, outcome)

	return SwipeResponse{Matched: true, Match: &MatchInfo{ID: outcome.MatchID, ConversationID: outcome.ConversationID, User: target}}, nil
}

func (s *Service) announceMatch(ctx context.Context, recipientID string, other profiles.Summary, outcome SwipeOutcome) {
	info := MatchInfo{ID: outcome.MatchID, ConversationID: outcome.ConversationID, User: other}
	s.pub.Publish(recipientID, realtime.Event{Type: "match.new", Data: info})
	name := other.FirstName
	if name == "" {
		name = "quelqu'un"
	}
	s.notifier.Notify(ctx, notifications.NewNotification{
		UserID: recipientID, Type: notifications.TypeMatch,
		Title: "C'est un match !", Body: "Toi et " + name + " vous plaisez mutuellement. Dis bonjour !",
		Data: map[string]string{"matchId": outcome.MatchID, "conversationId": outcome.ConversationID, "userId": other.ID},
	})
}

func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	removed, err := s.repo.Unmatch(ctx, userID, matchID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrMatchNotFound
		}
		return err
	}
	PublishRemoval(s.pub, userID, removed)
	s.notifier.ForgetUser(ctx, userID, removed.OtherUserID)
	return nil
}

// PublishRemoval tells both members' devices that the match is gone.
func PublishRemoval(pub realtime.Publisher, userID string, removed RemovedMatch) {
	payload := map[string]string{"matchId": removed.MatchID, "conversationId": removed.ConversationID}
	pub.Publish(userID, realtime.Event{Type: "match.removed", Data: payload})
	pub.Publish(removed.OtherUserID, realtime.Event{Type: "match.removed", Data: payload})
}
