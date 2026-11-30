package safety

import (
	"context"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrSelf        = apperr.Invalid("self_target", "you cannot do this on your own account")
	ErrUnknownUser = apperr.NotFound("user_not_found", "member not found")
	ErrDetails     = apperr.Invalid("invalid_details", "details must be at most 1000 characters")
)

type Service struct {
	repo Repository
	pub  realtime.Publisher
}

func NewService(repo Repository, pub realtime.Publisher) *Service {
	return &Service{repo: repo, pub: pub}
}

func (s *Service) Block(ctx context.Context, userID, targetID string) error {
	if userID == targetID {
		return ErrSelf
	}
	matchID, err := s.repo.Block(ctx, userID, targetID)
	if err != nil {
		if errors.Is(err, errRepoUnknownUser) {
			return ErrUnknownUser
		}
		return err
	}
	if matchID != "" {
		event := realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": matchID}}
		s.pub.Publish(userID, event)
		s.pub.Publish(targetID, event)
	}
	return nil
}

func (s *Service) Unblock(ctx context.Context, userID, targetID string) error {
	return s.repo.Unblock(ctx, userID, targetID)
}

func (s *Service) ListBlocked(ctx context.Context, userID string, limit, offset int) ([]BlockedUser, error) {
	return s.repo.ListBlocked(ctx, userID, limit, offset)
}

// Report files a moderation report and, by default, blocks the member.
func (s *Service) Report(ctx context.Context, userID string, req ReportRequest) error {
	if userID == req.UserID {
		return ErrSelf
	}
	details := strings.TrimSpace(req.Details)
	if utf8.RuneCountInString(details) > 1000 {
		return ErrDetails
	}
	details = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return -1
		}
		return r
	}, details)
	if err := s.repo.Report(ctx, userID, req.UserID, req.Reason, details); err != nil {
		if errors.Is(err, errRepoUnknownUser) {
			return ErrUnknownUser
		}
		return err
	}
	if req.Block == nil || *req.Block {
		return s.Block(ctx, userID, req.UserID)
	}
	return nil
}
