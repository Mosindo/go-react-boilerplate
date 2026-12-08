package safety

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"example.com/api/internal/features/profiles"
	apperrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrSelfAction     = apperrors.BadRequest("self_action", "you cannot do this on your own account")
	ErrUnknownUser    = apperrors.NotFound("user_not_found", "user not found")
	ErrInvalidReason  = apperrors.BadRequest("invalid_reason", "unknown report reason")
	ErrDetailsTooLong = apperrors.BadRequest("details_too_long", "details must be at most 1000 characters")
)

const eventMatchEnded = "match.ended"

type ProfileReader interface {
	Summaries(ctx context.Context, userIDs []string) (map[string]profiles.Summary, error)
}

type Service struct {
	repo     Repository
	profiles ProfileReader
	pub      realtime.Publisher
}

func NewService(repo Repository, profiles ProfileReader, pub realtime.Publisher) *Service {
	return &Service{repo: repo, profiles: profiles, pub: pub}
}

func (s *Service) Block(ctx context.Context, blockerID, blockedID string) error {
	if blockerID == blockedID {
		return ErrSelfAction
	}
	ended, err := s.repo.Block(ctx, blockerID, blockedID)
	if err != nil {
		if errors.Is(err, errRepoUnknownUser) {
			return ErrUnknownUser
		}
		return err
	}
	for _, matchID := range ended {
		ev := realtime.Event{Type: eventMatchEnded, Data: map[string]string{"matchId": matchID}}
		s.pub.Publish(blockerID, ev)
		s.pub.Publish(blockedID, ev)
	}
	return nil
}

func (s *Service) Unblock(ctx context.Context, blockerID, blockedID string) error {
	return s.repo.Unblock(ctx, blockerID, blockedID)
}

func (s *Service) ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, error) {
	rows, err := s.repo.ListBlocks(ctx, blockerID, 200)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.UserID)
	}
	summaries, err := s.profiles.Summaries(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]BlockedUser, 0, len(rows))
	for _, r := range rows {
		// Only the name is exposed for blocked users; photos are not re-shared.
		sum := profiles.Summary{UserID: r.UserID, FirstName: summaries[r.UserID].FirstName}
		out = append(out, BlockedUser{User: sum, BlockedAt: r.BlockedAt})
	}
	return out, nil
}

// Report files a moderation report and blocks the reported user, so that the
// reporter is protected right away without a second action.
func (s *Service) Report(ctx context.Context, reporterID, reportedID, reason, details string) error {
	if reporterID == reportedID {
		return ErrSelfAction
	}
	reason = strings.TrimSpace(reason)
	if !slices.Contains(ReportReasons, reason) {
		return ErrInvalidReason
	}
	details = strings.TrimSpace(details)
	if utf8.RuneCountInString(details) > MaxReportDetailsRunes {
		return ErrDetailsTooLong
	}
	if err := s.repo.Report(ctx, reporterID, reportedID, reason, details); err != nil {
		if errors.Is(err, errRepoUnknownUser) {
			return ErrUnknownUser
		}
		return err
	}
	return s.Block(ctx, reporterID, reportedID)
}
