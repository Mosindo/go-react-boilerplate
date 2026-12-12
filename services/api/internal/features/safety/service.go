package safety

import (
	"context"
	"log"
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

func (s *Service) Block(ctx context.Context, blockerID, blockedID string) error {
	if blockerID == blockedID {
		return ErrSelf
	}
	removed, err := s.repo.Block(ctx, blockerID, blockedID)
	if err != nil {
		return err
	}
	s.notifyRemoved(ctx, removed, blockerID, blockedID)
	return nil
}

func (s *Service) Unblock(ctx context.Context, blockerID, blockedID string) error {
	return s.repo.Unblock(ctx, blockerID, blockedID)
}

func (s *Service) ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, error) {
	return s.repo.ListBlocks(ctx, blockerID)
}

func (s *Service) Report(ctx context.Context, reporterID, reportedID, reason, details string) (string, error) {
	if reporterID == reportedID {
		return "", ErrSelf
	}
	if !slices.Contains(ReportReasons, reason) {
		return "", ErrInvalidReason
	}
	details = strings.TrimSpace(details)
	if utf8.RuneCountInString(details) > MaxReportDetails {
		return "", ErrDetailsLength
	}
	id, removed, err := s.repo.Report(ctx, reporterID, reportedID, reason, details)
	if err != nil {
		return "", err
	}
	log.Printf(`{"event":"report_created","report_id":%q,"reason":%q}`, id, reason)
	s.notifyRemoved(ctx, removed, reporterID, reportedID)
	return id, nil
}

func (s *Service) notifyRemoved(ctx context.Context, matchIDs []string, a, b string) {
	for _, matchID := range matchIDs {
		s.publisher.Publish(ctx, []string{a, b}, "match.removed", map[string]string{"matchId": matchID})
	}
}
