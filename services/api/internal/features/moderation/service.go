package moderation

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"example.com/api/internal/platform/realtime"
)

var (
	ErrSelf          = errors.New("cannot target yourself")
	ErrInvalidReason = errors.New("invalid report reason")
	ErrDetailsLength = errors.New("details too long")
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

// Block hides both members from each other everywhere (discovery, profile,
// chat) and ends any existing match.
func (s *Service) Block(ctx context.Context, blockerID, blockedID string) error {
	if blockerID == blockedID {
		return ErrSelf
	}
	matchID, err := s.repo.Block(ctx, blockerID, blockedID)
	if err != nil {
		return err
	}
	if matchID != "" {
		// Indistinguishable from an unmatch for the blocked member.
		event := realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": matchID}}
		s.publisher.Publish(blockedID, event)
		s.publisher.Publish(blockerID, event)
	}
	return nil
}

func (s *Service) Unblock(ctx context.Context, blockerID, blockedID string) error {
	return s.repo.Unblock(ctx, blockerID, blockedID)
}

func (s *Service) ListBlocked(ctx context.Context, blockerID string, limit, offset int) ([]BlockedUser, error) {
	return s.repo.ListBlocked(ctx, blockerID, limit, offset)
}

// Report records a report for moderators and blocks the reported member so the
// reporter is protected immediately.
func (s *Service) Report(ctx context.Context, reporterID, reportedID, reason, details string) (ReportResponse, error) {
	if reporterID == reportedID {
		return ReportResponse{}, ErrSelf
	}
	reason = strings.TrimSpace(reason)
	if !slices.Contains(Reasons, reason) {
		return ReportResponse{}, ErrInvalidReason
	}
	details = strings.TrimSpace(details)
	if utf8.RuneCountInString(details) > maxDetailsRunes {
		return ReportResponse{}, ErrDetailsLength
	}
	report, err := s.repo.CreateReport(ctx, reporterID, reportedID, reason, details)
	if err != nil {
		return ReportResponse{}, err
	}
	if err := s.Block(ctx, reporterID, reportedID); err != nil {
		return ReportResponse{}, err
	}
	return report, nil
}
