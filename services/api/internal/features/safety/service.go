package safety

import (
	"context"
	"errors"
	"log"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	apperr "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/realtime"
)

const maxReportDetails = 1000

var (
	ErrSelfAction    = apperr.BadRequest("self_action", "action impossible sur votre propre compte")
	ErrUserNotFound  = apperr.NotFound("user_not_found", "membre introuvable")
	ErrInvalidReason = apperr.BadRequest("invalid_reason", "motif de signalement invalide")
	ErrDetailsLong   = apperr.BadRequest("details_too_long", "détails trop longs (1000 caractères maximum)")
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

// Block hides both members from each other everywhere (discovery, profile
// views, chat) and removes their match if any.
func (s *Service) Block(ctx context.Context, userID, targetID string) error {
	if userID == targetID {
		return ErrSelfAction
	}
	matchID, err := s.repo.Block(ctx, userID, targetID)
	if err != nil {
		if errors.Is(err, ErrRepositoryUserNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if matchID != "" {
		payload := map[string]string{"matchId": matchID}
		s.publisher.Publish(targetID, realtime.Event{Type: realtime.EventMatchRemoved, Data: payload})
		s.publisher.Publish(userID, realtime.Event{Type: realtime.EventMatchRemoved, Data: payload})
	}
	return nil
}

func (s *Service) Unblock(ctx context.Context, userID, targetID string) error {
	return s.repo.Unblock(ctx, userID, targetID)
}

func (s *Service) ListBlocks(ctx context.Context, userID string) ([]BlockedUser, error) {
	return s.repo.ListBlocks(ctx, userID, 200)
}

// Report records a report for moderators and blocks the reported member so
// the reporter is protected immediately.
func (s *Service) Report(ctx context.Context, userID string, req ReportRequest) error {
	targetID := strings.ToLower(req.UserID)
	if userID == targetID {
		return ErrSelfAction
	}
	reason := strings.TrimSpace(req.Reason)
	if !slices.Contains(ReportReasons, reason) {
		return ErrInvalidReason
	}
	details := strings.Map(func(r rune) rune {
		if r != '\n' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.TrimSpace(req.Details))
	if utf8.RuneCountInString(details) > maxReportDetails {
		return ErrDetailsLong
	}
	if err := s.repo.Report(ctx, userID, targetID, reason, details); err != nil {
		if errors.Is(err, ErrRepositoryUserNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	log.Printf(`{"event":"report_created","reason":%q}`, reason)
	return s.Block(ctx, userID, targetID)
}
