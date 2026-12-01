package matching

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrProfileIncomplete = errors.New("complete your profile (with at least one photo) first")
	ErrSelfSwipe         = errors.New("you cannot swipe on yourself")
	ErrTargetUnavailable = errors.New("this profile is no longer available")
	ErrAlreadySwiped     = errors.New("you already answered this profile")
	ErrMatchNotFound     = errors.New("match not found")
)

// CardLoader builds privacy-safe public profiles in batch.
type CardLoader interface {
	LoadCards(ctx context.Context, viewerID string, userIDs []string) (map[string]profiles.Card, error)
}

// Notifier persists in-app notifications.
type Notifier interface {
	Notify(ctx context.Context, userID, kind, title, body string, data map[string]string)
}

type Service struct {
	repo      Repository
	cards     CardLoader
	ranker    Ranker
	notifier  Notifier
	publisher realtime.Publisher
	now       func() time.Time
}

const candidatePoolSize = 200

func NewService(repo Repository, cards CardLoader, ranker Ranker, notifier Notifier, publisher realtime.Publisher) *Service {
	if ranker == nil {
		ranker = HeuristicRanker{}
	}
	return &Service{repo: repo, cards: cards, ranker: ranker, notifier: notifier, publisher: publisher, now: time.Now}
}

func (s *Service) ensureReady(ctx context.Context, userID string) error {
	ready, err := s.repo.ViewerReady(ctx, userID)
	if err != nil {
		return err
	}
	if !ready {
		return ErrProfileIncomplete
	}
	return nil
}

// Discover returns the next profiles to review, best first.
func (s *Service) Discover(ctx context.Context, userID string, limit int) ([]profiles.Card, error) {
	if err := s.ensureReady(ctx, userID); err != nil {
		return nil, err
	}
	_ = s.repo.TouchActivity(ctx, userID)

	pool, err := s.repo.Candidates(ctx, userID, candidatePoolSize)
	if err != nil {
		return nil, err
	}
	ranked := s.ranker.Rank(pool, s.now())
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	ids := make([]string, len(ranked))
	for i, c := range ranked {
		ids[i] = c.UserID
	}
	cards, err := s.cards.LoadCards(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]profiles.Card, 0, len(ids))
	for _, id := range ids {
		if card, ok := cards[id]; ok {
			out = append(out, card)
		}
	}
	return out, nil
}

// Swipe records a decision; on a mutual like both members get a match
// notification and a realtime event.
func (s *Service) Swipe(ctx context.Context, userID, targetID, action string) (SwipeResponse, error) {
	if userID == targetID {
		return SwipeResponse{}, ErrSelfSwipe
	}
	if action != ActionLike && action != ActionPass {
		return SwipeResponse{}, errors.New("invalid action")
	}
	if err := s.ensureReady(ctx, userID); err != nil {
		return SwipeResponse{}, err
	}

	result, err := s.repo.Swipe(ctx, userID, targetID, action)
	if err != nil {
		switch {
		case errors.Is(err, ErrRepoTargetUnavailable):
			return SwipeResponse{}, ErrTargetUnavailable
		case errors.Is(err, ErrRepoAlreadySwiped):
			return SwipeResponse{}, ErrAlreadySwiped
		}
		return SwipeResponse{}, err
	}
	if result == nil {
		return SwipeResponse{Matched: false}, nil
	}

	mine, err := s.summary(ctx, userID, result.MatchID)
	if err != nil {
		return SwipeResponse{}, err
	}
	s.announceMatch(ctx, userID, targetID, result.MatchID, mine)
	return SwipeResponse{Matched: true, Match: &mine}, nil
}

func (s *Service) announceMatch(ctx context.Context, userID, targetID, matchID string, mine MatchSummary) {
	theirs, err := s.summary(ctx, targetID, matchID)
	if err != nil {
		return
	}
	if s.publisher != nil {
		s.publisher.Publish(userID, "match.created", mine)
		s.publisher.Publish(targetID, "match.created", theirs)
	}
	if s.notifier != nil {
		s.notifier.Notify(ctx, userID, "match", "Nouveau match !",
			"Vous et "+mine.User.FirstName+" vous plaisez mutuellement.",
			map[string]string{"matchId": matchID, "conversationId": mine.ConversationID, "userId": targetID})
		s.notifier.Notify(ctx, targetID, "match", "Nouveau match !",
			"Vous et "+theirs.User.FirstName+" vous plaisez mutuellement.",
			map[string]string{"matchId": matchID, "conversationId": theirs.ConversationID, "userId": userID})
	}
}

func (s *Service) summary(ctx context.Context, viewerID, matchID string) (MatchSummary, error) {
	m, err := s.repo.GetMatch(ctx, viewerID, matchID)
	if err != nil {
		if errors.Is(err, ErrRepoMatchNotFound) {
			return MatchSummary{}, ErrMatchNotFound
		}
		return MatchSummary{}, err
	}
	summaries, err := s.withCards(ctx, viewerID, []storedMatch{m})
	if err != nil {
		return MatchSummary{}, err
	}
	if len(summaries) == 0 {
		return MatchSummary{}, ErrMatchNotFound
	}
	return summaries[0], nil
}

func (s *Service) withCards(ctx context.Context, viewerID string, matches []storedMatch) ([]MatchSummary, error) {
	ids := make([]string, len(matches))
	for i, m := range matches {
		ids[i] = m.OtherUserID
	}
	cards, err := s.cards.LoadCards(ctx, viewerID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]MatchSummary, 0, len(matches))
	for _, m := range matches {
		card, ok := cards[m.OtherUserID]
		if !ok {
			continue
		}
		out = append(out, MatchSummary{
			ID:             m.ID,
			ConversationID: m.ConversationID,
			CreatedAt:      m.CreatedAt,
			User:           card,
			LastMessage:    m.LastMessage,
			UnreadCount:    m.UnreadCount,
		})
	}
	return out, nil
}

func (s *Service) ListMatches(ctx context.Context, userID string, limit, offset int) ([]MatchSummary, error) {
	matches, err := s.repo.ListMatches(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return s.withCards(ctx, userID, matches)
}

func (s *Service) GetMatch(ctx context.Context, userID, matchID string) (MatchSummary, error) {
	return s.summary(ctx, userID, matchID)
}

func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	other, err := s.repo.Unmatch(ctx, userID, matchID)
	if err != nil {
		if errors.Is(err, ErrRepoMatchNotFound) {
			return ErrMatchNotFound
		}
		return err
	}
	if s.publisher != nil {
		payload := map[string]string{"matchId": matchID}
		s.publisher.Publish(other, "match.removed", payload)
		s.publisher.Publish(userID, "match.removed", payload)
	}
	return nil
}

func (s *Service) ResetPasses(ctx context.Context, userID string) (int64, error) {
	return s.repo.ResetPasses(ctx, userID)
}
