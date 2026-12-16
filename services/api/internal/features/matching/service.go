package matching

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

type Notifier interface {
	Notify(ctx context.Context, userID, kind, title, body string, data map[string]string)
}

type PhotoSigner interface {
	SignPhotos(stored []profiles.StoredPhoto) []profiles.Photo
}

type Service struct {
	repo      Repository
	notifier  Notifier
	publisher realtime.Publisher
	photos    PhotoSigner
	now       func() time.Time
}

func NewService(repo Repository, notifier Notifier, publisher realtime.Publisher, photos PhotoSigner) *Service {
	return &Service{repo: repo, notifier: notifier, publisher: publisher, photos: photos, now: time.Now}
}

func (s *Service) Swipe(ctx context.Context, userID, targetID, action string) (SwipeResult, error) {
	if userID == targetID {
		return SwipeResult{}, ErrCannotSwipeSelf
	}
	outcome, err := s.repo.Swipe(ctx, userID, targetID, action)
	if err != nil {
		return SwipeResult{}, err
	}
	result := SwipeResult{Action: outcome.Direction, AlreadySwiped: !outcome.Inserted, Matched: outcome.MatchID != ""}
	if outcome.MatchID == "" {
		return result, nil
	}

	mine, err := s.repo.GetMatch(ctx, userID, outcome.MatchID)
	if err != nil {
		return SwipeResult{}, err
	}
	summary := s.toSummary(mine)
	result.Match = &summary

	if outcome.MatchCreated {
		s.announceMatch(ctx, userID, targetID, summary)
	}
	return result, nil
}

// announceMatch notifies both people, each with the other person's summary.
func (s *Service) announceMatch(ctx context.Context, userID, targetID string, mine MatchSummary) {
	s.publisher.Publish(ctx, []string{userID}, realtime.Event{Type: "match.created", Data: mine})
	data := map[string]string{"matchId": mine.ID}
	s.notifier.Notify(ctx, userID, notifications.TypeMatch, "Nouveau match !", "Vous et "+mine.Partner.FirstName+" vous plaisez mutuellement.", data)

	theirs, err := s.repo.GetMatch(ctx, targetID, mine.ID)
	if err != nil {
		return
	}
	theirSummary := s.toSummary(theirs)
	s.publisher.Publish(ctx, []string{targetID}, realtime.Event{Type: "match.created", Data: theirSummary})
	s.notifier.Notify(ctx, targetID, notifications.TypeMatch, "Nouveau match !", "Vous et "+theirSummary.Partner.FirstName+" vous plaisez mutuellement.", data)
}

func (s *Service) ListMatches(ctx context.Context, userID string, limit, offset int) ([]MatchSummary, error) {
	stored, err := s.repo.ListMatches(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]MatchSummary, 0, len(stored))
	for _, m := range stored {
		out = append(out, s.toSummary(m))
	}
	return out, nil
}

func (s *Service) GetMatch(ctx context.Context, userID, matchID string) (MatchSummary, error) {
	m, err := s.repo.GetMatch(ctx, userID, matchID)
	if err != nil {
		return MatchSummary{}, err
	}
	return s.toSummary(m), nil
}

// Unmatch deletes the match and the conversation for both people. Swipes are
// kept so the two profiles never reappear to each other.
func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	partnerID, err := s.repo.DeleteMatch(ctx, userID, matchID)
	if err != nil {
		return err
	}
	s.publisher.Publish(ctx, []string{userID, partnerID}, realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": matchID}})
	return nil
}

// ResetPasses lets passed profiles show up again in discovery.
func (s *Service) ResetPasses(ctx context.Context, userID string) (int64, error) {
	return s.repo.ResetPasses(ctx, userID)
}

// PrepareAccountDeletion tells former matches their conversation disappeared.
func (s *Service) PrepareAccountDeletion(ctx context.Context, userID string) (func(), error) {
	partners, err := s.repo.PartnerIDs(ctx, userID)
	if err != nil {
		return nil, err
	}
	return func() {
		if len(partners) > 0 {
			s.publisher.Publish(context.Background(), partners, realtime.Event{Type: "match.removed", Data: map[string]string{"userId": userID}})
		}
	}, nil
}

func (s *Service) toSummary(m storedMatch) MatchSummary {
	summary := MatchSummary{
		ID:             m.ID,
		CreatedAt:      m.CreatedAt,
		LastActivityAt: m.LastActivityAt,
		Partner: Partner{
			UserID:    m.PartnerID,
			FirstName: m.FirstName,
			Age:       profiles.Age(m.Birthdate, s.now()),
		},
		LastMessage: m.LastMessage,
		UnreadCount: m.UnreadCount,
	}
	if m.Photo != nil {
		signed := s.photos.SignPhotos([]profiles.StoredPhoto{*m.Photo})
		summary.Partner.Photo = &signed[0]
	}
	return summary
}

func IsNotFound(err error) bool {
	return errors.Is(err, ErrMatchNotFound) || errors.Is(err, ErrTargetUnavailable)
}
