package safety

import (
	"context"
	"strings"
	"unicode/utf8"

	"example.com/api/internal/platform/realtime"
)

const maxReportDetailsRunes = 1000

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
	s.announceRemoval(ctx, matchID, userID, targetID)
	return nil
}

func (s *Service) Unblock(ctx context.Context, userID, targetID string) error {
	return s.repo.Unblock(ctx, userID, targetID)
}

func (s *Service) ListBlocks(ctx context.Context, userID string, limit, offset int) ([]BlockedUser, error) {
	return s.repo.ListBlocks(ctx, userID, limit, offset)
}

func (s *Service) Report(ctx context.Context, userID, targetID, reason, details string) error {
	if userID == targetID {
		return ErrSelfAction
	}
	cleaned := strings.TrimSpace(details)
	if utf8.RuneCountInString(cleaned) > maxReportDetailsRunes {
		cleaned = string([]rune(cleaned)[:maxReportDetailsRunes])
	}
	matchID, err := s.repo.Report(ctx, userID, targetID, reason, cleaned)
	if err != nil {
		return err
	}
	s.announceRemoval(ctx, matchID, userID, targetID)
	return nil
}

func (s *Service) announceRemoval(ctx context.Context, matchID, userID, targetID string) {
	if matchID == "" {
		return
	}
	s.publisher.Publish(ctx, []string{userID, targetID}, realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": matchID}})
}
