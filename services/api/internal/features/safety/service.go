package safety

import (
	"context"
	"errors"
	"log"
	"slices"
	"strings"
	"unicode"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrInvalidUser    = apperr.BadRequest("invalid_id", "Identifiant invalide.")
	ErrSelf           = apperr.BadRequest("self_action", "Action impossible sur votre propre compte.")
	ErrUserNotFound   = apperr.NotFound("user_not_found", "Membre introuvable.")
	ErrInvalidReason  = apperr.BadRequest("invalid_reason", "Motif de signalement invalide.")
	ErrDetailsTooLong = apperr.BadRequest("details_too_long", "Le détail ne peut pas dépasser 1000 caractères.")
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

func (s *Service) Block(ctx context.Context, userID, targetRaw string) error {
	target, err := s.target(userID, targetRaw)
	if err != nil {
		return err
	}
	ended, err := s.repo.Block(ctx, userID, target)
	if err != nil {
		if errors.Is(err, errRepoUserNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	s.notifyEnded(userID, target, ended)
	return nil
}

func (s *Service) Unblock(ctx context.Context, userID, targetRaw string) error {
	target, err := s.target(userID, targetRaw)
	if err != nil {
		return err
	}
	return s.repo.Unblock(ctx, userID, target)
}

func (s *Service) ListBlocks(ctx context.Context, userID string) ([]BlockedUser, error) {
	return s.repo.ListBlocks(ctx, userID)
}

func (s *Service) Report(ctx context.Context, userID string, req ReportRequest) (string, error) {
	target, err := s.target(userID, req.UserID)
	if err != nil {
		return "", err
	}
	reason := strings.TrimSpace(req.Reason)
	if !slices.Contains(ReportReasons, reason) {
		return "", ErrInvalidReason
	}
	details := strings.Map(func(r rune) rune {
		if r != '\n' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.TrimSpace(req.Details))
	if len([]rune(details)) > 1000 {
		return "", ErrDetailsTooLong
	}
	id, ended, err := s.repo.Report(ctx, userID, target, reason, details)
	if err != nil {
		if errors.Is(err, errRepoUserNotFound) {
			return "", ErrUserNotFound
		}
		return "", err
	}
	// Moderation hook: plug a queue or alerting here. Logged without free-text details.
	log.Printf(`{"event":"report_created","report_id":%q,"reason":%q}`, id, reason)
	s.notifyEnded(userID, target, ended)
	return id, nil
}

func (s *Service) target(userID, raw string) (string, error) {
	target := strings.ToLower(strings.TrimSpace(raw))
	if !httpx.IsUUID(target) {
		return "", ErrInvalidUser
	}
	if target == userID {
		return "", ErrSelf
	}
	return target, nil
}

func (s *Service) notifyEnded(userID, target string, ended *endedMatch) {
	if ended == nil {
		return
	}
	data := map[string]string{"matchId": ended.MatchID, "conversationId": ended.ConversationID}
	s.publisher.Publish(userID, realtime.Event{Type: "match.ended", Data: data})
	s.publisher.Publish(target, realtime.Event{Type: "match.ended", Data: data})
}
