package safety

import (
	"context"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrSelfAction     = errors.New("you cannot do this on your own account")
	ErrInvalidReason  = errors.New("invalid report reason")
	ErrDetailsTooLong = errors.New("details must be 1000 characters or fewer")
)

// MatchEnder ends an active match (matching.Service). ErrNoMatch-style errors
// are ignored by the caller because there may be no match to end.
type MatchEnder interface {
	EndMatch(ctx context.Context, userID, otherID string) error
}

type Service struct {
	repo    Repository
	matches MatchEnder
}

func NewService(repo Repository, matches MatchEnder) *Service {
	return &Service{repo: repo, matches: matches}
}

// Block hides both members from each other everywhere (discovery, profile,
// chat, photos) and ends any active match, deleting the conversation.
func (s *Service) Block(ctx context.Context, blockerID, blockedID string) error {
	if blockerID == blockedID {
		return ErrSelfAction
	}
	if err := s.repo.Block(ctx, blockerID, blockedID); err != nil {
		return err
	}
	if s.matches != nil {
		_ = s.matches.EndMatch(ctx, blockerID, blockedID)
	}
	return nil
}

func (s *Service) Unblock(ctx context.Context, blockerID, blockedID string) error {
	return s.repo.Unblock(ctx, blockerID, blockedID)
}

func (s *Service) ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, error) {
	return s.repo.ListBlocks(ctx, blockerID)
}

// Report stores a moderation report and blocks the reported member so the
// reporter is protected immediately, without waiting for a review.
func (s *Service) Report(ctx context.Context, reporterID string, req ReportRequest, reportedID string) (ReportResponse, error) {
	if reporterID == reportedID {
		return ReportResponse{}, ErrSelfAction
	}
	reason := strings.TrimSpace(req.Reason)
	if !validReason(reason) {
		return ReportResponse{}, ErrInvalidReason
	}
	details := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return -1
		}
		return r
	}, strings.TrimSpace(req.Details))
	if utf8.RuneCountInString(details) > MaxReportDetailsRunes {
		return ReportResponse{}, ErrDetailsTooLong
	}
	resp, err := s.repo.CreateReport(ctx, reporterID, reportedID, reason, details)
	if err != nil {
		return ReportResponse{}, err
	}
	if err := s.Block(ctx, reporterID, reportedID); err != nil {
		return ReportResponse{}, err
	}
	return resp, nil
}

func validReason(reason string) bool {
	for _, r := range ReportReasons {
		if r == reason {
			return true
		}
	}
	return false
}
