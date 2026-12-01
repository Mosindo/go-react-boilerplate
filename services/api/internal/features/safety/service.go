package safety

import (
	"context"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/platform/realtime"
)

var (
	ErrSelf          = errors.New("you cannot do this on your own account")
	ErrUserNotFound  = errors.New("member not found")
	ErrNotBlocked    = errors.New("this member is not blocked")
	ErrInvalidReason = errors.New("invalid report reason")
	ErrDetailsLength = errors.New("details must be 1000 characters or less")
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
		return ErrSelf
	}
	matchID, err := s.repo.Block(ctx, userID, targetID)
	if err != nil {
		if errors.Is(err, ErrRepoUserNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if matchID != "" && s.publisher != nil {
		// Same event as an unmatch: the blocked member is not told they
		// were blocked.
		payload := map[string]string{"matchId": matchID}
		s.publisher.Publish(targetID, "match.removed", payload)
		s.publisher.Publish(userID, "match.removed", payload)
	}
	return nil
}

func (s *Service) Unblock(ctx context.Context, userID, targetID string) error {
	err := s.repo.Unblock(ctx, userID, targetID)
	if errors.Is(err, ErrRepoNotBlocked) {
		return ErrNotBlocked
	}
	return err
}

func (s *Service) ListBlocks(ctx context.Context, userID string, limit, offset int) ([]BlockedUser, error) {
	return s.repo.ListBlocks(ctx, userID, limit, offset)
}

func validReason(reason string) bool {
	for _, r := range ReportReasons {
		if r == reason {
			return true
		}
	}
	return false
}

// Report files a moderation report and blocks the reported member so the
// reporter is immediately protected.
func (s *Service) Report(ctx context.Context, userID string, req ReportRequest) error {
	target := strings.ToLower(req.UserID)
	if userID == target {
		return ErrSelf
	}
	reason := strings.ToLower(strings.TrimSpace(req.Reason))
	if !validReason(reason) {
		return ErrInvalidReason
	}
	details := strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, req.Details))
	if utf8.RuneCountInString(details) > 1000 {
		return ErrDetailsLength
	}
	if _, err := s.repo.Report(ctx, userID, target, reason, details); err != nil {
		if errors.Is(err, ErrRepoUserNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	return s.Block(ctx, userID, target)
}
