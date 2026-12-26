package safety

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrUserNotFound   = apperr.NotFound("user_not_found", "user not found")
	ErrSelf           = apperr.Validation("invalid_user", "you cannot do this to yourself")
	ErrInvalidUser    = apperr.Validation("invalid_user", "userId must be a valid id")
	ErrInvalidReason  = apperr.Validation("invalid_reason", "unknown report reason")
	ErrDetailsTooLong = apperr.Validation("details_too_long", "details are limited to 1000 characters")
)

type Service struct {
	repo      Repository
	signer    *media.Signer
	publisher realtime.Publisher
}

func NewService(repo Repository, signer *media.Signer, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, signer: signer, publisher: publisher}
}

func (s *Service) Block(ctx context.Context, userID, targetID string) error {
	targetID, err := validateTarget(userID, targetID)
	if err != nil {
		return err
	}
	matchID, err := s.repo.Block(ctx, userID, targetID)
	if err != nil {
		return mapErr(err)
	}
	s.publishEnded(userID, targetID, matchID)
	return nil
}

func (s *Service) Unblock(ctx context.Context, userID, targetID string) error {
	targetID, err := validateTarget(userID, targetID)
	if err != nil {
		return err
	}
	return s.repo.Unblock(ctx, userID, targetID)
}

func (s *Service) ListBlocks(ctx context.Context, userID string) ([]BlockedUser, error) {
	rows, err := s.repo.ListBlocks(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]BlockedUser, 0, len(rows))
	for _, row := range rows {
		b := row.BlockedUser
		if row.PhotoID != nil {
			url := s.signer.PhotoURL(*row.PhotoID)
			b.PhotoURL = &url
		}
		out = append(out, b)
	}
	return out, nil
}

// ListEndedMatches lists recent former matches. Without it, someone could
// harass a member and then unmatch to become impossible to report. It does not
// tell who ended the match nor how.
func (s *Service) ListEndedMatches(ctx context.Context, userID string) ([]EndedMatch, error) {
	return s.repo.ListEndedMatches(ctx, userID)
}

// Report files a moderation report and blocks the reported user so the
// reporter is immediately protected.
func (s *Service) Report(ctx context.Context, userID, targetID, reason, details string) error {
	targetID, err := validateTarget(userID, targetID)
	if err != nil {
		return err
	}
	if !slices.Contains(ReportReasons, reason) {
		return ErrInvalidReason
	}
	details = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, details))
	if utf8.RuneCountInString(details) > 1000 {
		return ErrDetailsTooLong
	}
	matchID, err := s.repo.Report(ctx, userID, targetID, reason, details)
	if err != nil {
		return mapErr(err)
	}
	s.publishEnded(userID, targetID, matchID)
	return nil
}

func (s *Service) publishEnded(userID, targetID string, matchID *string) {
	if matchID == nil {
		return
	}
	evt := realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": *matchID}}
	s.publisher.Publish(userID, evt)
	s.publisher.Publish(targetID, evt)
}

func validateTarget(userID, targetID string) (string, error) {
	targetID = strings.ToLower(strings.TrimSpace(targetID))
	if !httpx.IsUUID(targetID) {
		return "", ErrInvalidUser
	}
	if targetID == userID {
		return "", ErrSelf
	}
	return targetID, nil
}

func mapErr(err error) error {
	if errors.Is(err, errRepoUserNotFound) {
		return ErrUserNotFound
	}
	return err
}
