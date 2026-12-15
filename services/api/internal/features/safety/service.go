package safety

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"example.com/api/internal/platform/realtime"
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

func (s *Service) Block(ctx context.Context, userID, targetID string) error {
	if userID == targetID {
		return ErrSelfAction
	}
	matchID, err := s.repo.Block(ctx, userID, targetID)
	if err != nil {
		return err
	}
	s.announceRemoval(userID, targetID, matchID)
	return nil
}

func (s *Service) Unblock(ctx context.Context, userID, targetID string) error {
	return s.repo.Unblock(ctx, userID, targetID)
}

func (s *Service) ListBlocked(ctx context.Context, userID string, limit, offset int) ([]BlockedUser, error) {
	items, err := s.repo.ListBlocked(ctx, userID, limit, offset)
	if items == nil && err == nil {
		items = []BlockedUser{}
	}
	return items, err
}

func (s *Service) Report(ctx context.Context, userID string, req ReportRequest) error {
	if userID == req.UserID {
		return ErrSelfAction
	}
	reason := strings.TrimSpace(req.Reason)
	if !slices.Contains(Reasons, reason) {
		return ErrInvalidReason
	}
	details := strings.TrimSpace(req.Details)
	if utf8.RuneCountInString(details) > 1000 {
		return ErrDetailsLength
	}
	return s.repo.Report(ctx, userID, req.UserID, reason, details, FlagThreshold)
}

func (s *Service) announceRemoval(userID, targetID, matchID string) {
	if matchID == "" {
		return
	}
	ev := realtime.Event{Type: realtime.EventMatchRemoved, Data: map[string]string{"matchId": matchID}}
	s.publisher.Publish(userID, ev)
	s.publisher.Publish(targetID, ev)
}
