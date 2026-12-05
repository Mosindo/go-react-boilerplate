package safety

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"example.com/api/internal/features/profiles"
	platformerrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrSelfAction    = platformerrors.Invalid("self_action", "you cannot do this on your own account")
	ErrUserNotFound  = platformerrors.NotFound("user_not_found", "user not found")
	ErrInvalidReason = platformerrors.Invalid("invalid_reason", "unknown report reason")
	ErrInvalidDetail = platformerrors.Invalid("invalid_details", "details must be 1000 characters or less")
)

// CardLoader batch-loads public profile cards.
type CardLoader interface {
	Cards(ctx context.Context, viewerID string, userIDs []string) (map[string]profiles.Card, error)
}

type Service struct {
	repo      Repository
	cards     CardLoader
	publisher realtime.Publisher
}

func NewService(repo Repository, cards CardLoader, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, cards: cards, publisher: publisher}
}

func (s *Service) Block(ctx context.Context, blockerID, blockedID string) error {
	if blockerID == blockedID {
		return ErrSelfAction
	}
	matchID, err := s.repo.Block(ctx, blockerID, blockedID)
	return s.afterBlock(blockerID, blockedID, matchID, err)
}

func (s *Service) Unblock(ctx context.Context, blockerID, blockedID string) error {
	return s.repo.Unblock(ctx, blockerID, blockedID)
}

func (s *Service) ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, error) {
	stored, err := s.repo.ListBlocks(ctx, blockerID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(stored))
	for _, b := range stored {
		ids = append(ids, b.UserID)
	}
	cards, err := s.cards.Cards(ctx, blockerID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]BlockedUser, 0, len(stored))
	for _, b := range stored {
		item := BlockedUser{UserID: b.UserID, FirstName: "Membre", BlockedAt: b.BlockedAt}
		if card, ok := cards[b.UserID]; ok {
			item.FirstName = card.FirstName
			if len(card.Photos) > 0 {
				url := card.Photos[0].URL
				item.PhotoURL = &url
			}
		}
		out = append(out, item)
	}
	return out, nil
}

// Report stores the report for moderation and blocks the reported member so
// the reporter is protected immediately.
func (s *Service) Report(ctx context.Context, reporterID string, in ReportInput) error {
	reportedID := strings.ToLower(in.UserID)
	if reporterID == reportedID {
		return ErrSelfAction
	}
	if !validReason(in.Reason) {
		return ErrInvalidReason
	}
	details := strings.TrimSpace(in.Details)
	if utf8.RuneCountInString(details) > 1000 {
		return ErrInvalidDetail
	}
	matchID, err := s.repo.ReportAndBlock(ctx, reporterID, reportedID, in.Reason, details)
	return s.afterBlock(reporterID, reportedID, matchID, err)
}

func (s *Service) afterBlock(blockerID, blockedID, matchID string, err error) error {
	if errors.Is(err, errRepoUserNotFound) {
		return ErrUserNotFound
	}
	if err != nil {
		return err
	}
	if matchID != "" {
		event := realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": matchID}}
		s.publisher.Publish(blockerID, event)
		s.publisher.Publish(blockedID, event)
	}
	return nil
}

func validReason(reason string) bool {
	for _, r := range ReportReasons {
		if r == reason {
			return true
		}
	}
	return false
}
