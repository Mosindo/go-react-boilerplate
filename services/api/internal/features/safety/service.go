package safety

import (
	"context"
	"errors"
	"log"
	"strings"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrInvalidUser    = httpx.BadRequest("invalid_user", "invalid user")
	ErrUserNotFound   = httpx.NotFound("user_not_found", "user not found")
	ErrBlockNotFound  = httpx.NotFound("block_not_found", "this member is not blocked")
	ErrInvalidReason  = httpx.BadRequest("invalid_reason", "unknown report reason")
	ErrDetailsTooLong = httpx.BadRequest("details_too_long", "details are limited to 1000 characters")
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

func (s *Service) validateTarget(ctx context.Context, userID, targetID string) (string, error) {
	targetID = strings.ToLower(strings.TrimSpace(targetID))
	if !httpx.IsUUID(targetID) || targetID == userID {
		return "", ErrInvalidUser
	}
	exists, err := s.repo.UserExists(ctx, targetID)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", ErrUserNotFound
	}
	return targetID, nil
}

// Block hides both members from each other everywhere and ends their match. The blocked
// member is not told why the conversation disappeared.
func (s *Service) Block(ctx context.Context, userID, targetID string) error {
	targetID, err := s.validateTarget(ctx, userID, targetID)
	if err != nil {
		return err
	}
	matchID, err := s.repo.Block(ctx, userID, targetID)
	if err != nil {
		return err
	}
	s.announceRemoval(userID, targetID, matchID)
	return nil
}

func (s *Service) Unblock(ctx context.Context, userID, targetID string) error {
	targetID = strings.ToLower(strings.TrimSpace(targetID))
	if !httpx.IsUUID(targetID) {
		return ErrInvalidUser
	}
	if err := s.repo.Unblock(ctx, userID, targetID); err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrBlockNotFound
		}
		return err
	}
	return nil
}

func (s *Service) ListBlocks(ctx context.Context, userID string) ([]BlockedUser, error) {
	return s.repo.ListBlocks(ctx, userID)
}

// Report files a moderation report and blocks the reported member.
func (s *Service) Report(ctx context.Context, userID string, req ReportRequest) error {
	targetID, err := s.validateTarget(ctx, userID, req.UserID)
	if err != nil {
		return err
	}
	reason := strings.TrimSpace(req.Reason)
	if !ReportReasons[reason] {
		return ErrInvalidReason
	}
	details := strings.TrimSpace(req.Details)
	if len([]rune(details)) > 1000 {
		return ErrDetailsTooLong
	}
	matchID, err := s.repo.Report(ctx, userID, targetID, reason, details)
	if err != nil {
		return err
	}
	log.Printf(`{"event":"report_created","reason":%q}`, reason)
	s.announceRemoval(userID, targetID, matchID)
	return nil
}

func (s *Service) announceRemoval(userID, targetID, matchID string) {
	if matchID == "" {
		return
	}
	payload := map[string]string{"matchId": matchID}
	s.publisher.Publish(userID, "match.removed", payload)
	s.publisher.Publish(targetID, "match.removed", payload)
}
