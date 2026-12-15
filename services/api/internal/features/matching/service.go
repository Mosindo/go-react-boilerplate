package matching

import (
	"context"
	"fmt"
	"log"
	"time"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

// CardLoader is implemented by profiles.Service.
type CardLoader interface {
	Cards(ctx context.Context, viewerID string, userIDs []string) ([]profiles.Card, error)
	PhotoURL(storageKey string) string
}

// Notifier is implemented by notifications.Service.
type Notifier interface {
	Notify(ctx context.Context, userID, typ, title, body string, data map[string]string)
}

type Service struct {
	repo      Repository
	cards     CardLoader
	ranker    Ranker
	notifier  Notifier
	publisher realtime.Publisher
	now       func() time.Time
}

func NewService(repo Repository, cards CardLoader, notifier Notifier, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, cards: cards, ranker: SignalRanker{}, notifier: notifier, publisher: publisher, now: time.Now}
}

const (
	defaultDeckSize = 10
	maxDeckSize     = 30
	poolMultiplier  = 3
)

// Discover returns the next profiles to review, best first. Already-swiped,
// blocked, hidden, flagged and incompatible profiles are excluded server-side.
func (s *Service) Discover(ctx context.Context, userID string, limit int) ([]profiles.Card, error) {
	if limit <= 0 {
		limit = defaultDeckSize
	}
	if limit > maxDeckSize {
		limit = maxDeckSize
	}
	complete, err := s.repo.IsProfileComplete(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !complete {
		return nil, ErrProfileIncomplete
	}
	pool, err := s.repo.Candidates(ctx, userID, limit*poolMultiplier)
	if err != nil {
		return nil, err
	}
	ranked := s.ranker.Rank(pool, s.now(), limit)
	ids := make([]string, len(ranked))
	for i, c := range ranked {
		ids[i] = c.UserID
	}
	return s.cards.Cards(ctx, userID, ids)
}

func (s *Service) Swipe(ctx context.Context, userID string, req SwipeRequest) (SwipeResult, error) {
	if req.Action != ActionLike && req.Action != ActionPass {
		return SwipeResult{}, ErrInvalidAction
	}
	if req.TargetUserID == userID {
		return SwipeResult{}, ErrSelfSwipe
	}
	complete, err := s.repo.IsProfileComplete(ctx, userID)
	if err != nil {
		return SwipeResult{}, err
	}
	if !complete {
		return SwipeResult{}, ErrProfileIncomplete
	}
	// Never trust the client: the target must be someone this user could
	// actually have been shown.
	eligible, err := s.repo.IsEligibleTarget(ctx, userID, req.TargetUserID)
	if err != nil {
		return SwipeResult{}, err
	}
	if !eligible {
		return SwipeResult{}, ErrTargetUnavailable
	}

	created, err := s.repo.RecordSwipe(ctx, userID, req.TargetUserID, req.Action)
	if err != nil {
		return SwipeResult{}, err
	}
	if created == nil {
		return SwipeResult{Matched: false}, nil
	}

	cards, err := s.cards.Cards(ctx, userID, []string{req.TargetUserID})
	if err != nil || len(cards) == 0 {
		if err != nil {
			log.Printf(`{"event":"match_card_error","error":%q}`, err.Error())
		}
		return SwipeResult{Matched: true, Match: &SwipeMatch{ID: created.ID}}, nil
	}
	s.announceMatch(ctx, created.ID, userID, req.TargetUserID, cards[0].FirstName)
	return SwipeResult{Matched: true, Match: &SwipeMatch{ID: created.ID, Profile: cards[0]}}, nil
}

func (s *Service) announceMatch(ctx context.Context, matchID, swiperID, targetID, targetName string) {
	swiperName, err := s.repo.FirstName(ctx, swiperID)
	if err != nil {
		swiperName = "Quelqu'un"
	}
	for _, side := range []struct{ to, other, otherName string }{
		{swiperID, targetID, targetName},
		{targetID, swiperID, swiperName},
	} {
		data := map[string]string{"matchId": matchID, "userId": side.other, "firstName": side.otherName}
		s.publisher.Publish(side.to, realtime.Event{Type: realtime.EventMatchCreated, Data: data})
		s.notifier.Notify(ctx, side.to, "match", "Nouveau match !",
			fmt.Sprintf("Vous et %s vous plaisez mutuellement. Dites bonjour !", side.otherName), data)
	}
}

func (s *Service) ListMatches(ctx context.Context, userID string, limit, offset int) ([]Match, bool, error) {
	rows, err := s.repo.ListMatches(ctx, userID, limit+1, offset)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	now := s.now()
	out := make([]Match, 0, len(rows))
	for _, r := range rows {
		m := Match{
			ID:        r.ID,
			CreatedAt: r.CreatedAt,
			User: MatchUser{
				UserID:    r.OtherUserID,
				FirstName: r.OtherFirstName,
				Age:       profiles.AgeOn(r.OtherBirthdate, now),
				IsDemo:    r.OtherIsDemo,
			},
			UnreadCount:     r.UnreadCount,
			OtherLastReadAt: r.OtherLastReadAt,
		}
		if r.OtherPhotoKey != nil {
			m.User.PhotoURL = s.cards.PhotoURL(*r.OtherPhotoKey)
		}
		if r.LastBody != nil && r.LastSenderID != nil && r.LastCreatedAt != nil {
			m.LastMessage = &LastMessage{Body: *r.LastBody, SenderID: *r.LastSenderID, CreatedAt: *r.LastCreatedAt}
		}
		out = append(out, m)
	}
	return out, hasMore, nil
}

// Unmatch deletes the match and its conversation for both people. Both
// swipes stay recorded, so neither profile is shown to the other again.
func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	other, err := s.repo.DeleteMatch(ctx, userID, matchID)
	if err != nil {
		return err
	}
	ev := realtime.Event{Type: realtime.EventMatchRemoved, Data: map[string]string{"matchId": matchID}}
	s.publisher.Publish(other, ev)
	s.publisher.Publish(userID, ev)
	return nil
}
