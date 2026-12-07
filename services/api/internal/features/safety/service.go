package safety

import (
	"context"
	"log"
	"slices"
	"strings"
	"unicode/utf8"

	"example.com/api/internal/platform/realtime"
)

type Publisher interface {
	Publish(userID string, event realtime.Event)
}

type Service struct {
	repo Repository
	pub  Publisher
}

func NewService(repo Repository, pub Publisher) *Service {
	return &Service{repo: repo, pub: pub}
}

func (s *Service) Block(ctx context.Context, blockerID, blockedID string) error {
	if blockerID == blockedID {
		return ErrSelfAction
	}
	exists, err := s.repo.UserExists(ctx, blockedID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrUserNotFound
	}
	ended, err := s.repo.Block(ctx, blockerID, blockedID)
	if err != nil {
		return err
	}
	// Both sides drop the conversation; the blocked member is not told why.
	for _, e := range ended {
		event := realtime.Event{"type": "unmatch", "matchId": e.MatchID, "conversationId": e.ConversationID}
		s.pub.Publish(blockerID, event)
		s.pub.Publish(blockedID, event)
	}
	return nil
}

func (s *Service) Unblock(ctx context.Context, blockerID, blockedID string) error {
	return s.repo.Unblock(ctx, blockerID, blockedID)
}

func (s *Service) ListBlocks(ctx context.Context, blockerID string, limit, offset int) ([]BlockedUser, error) {
	return s.repo.ListBlocks(ctx, blockerID, limit, offset)
}

// Report files a moderation report and, for safety, always blocks the
// reported member as well so the reporter never sees them again.
func (s *Service) Report(ctx context.Context, reporterID, reportedID, reason, details string) (string, error) {
	reason = strings.TrimSpace(reason)
	details = strings.TrimSpace(details)
	if err := ValidateReport(reporterID, reportedID, reason, details); err != nil {
		return "", err
	}
	exists, err := s.repo.UserExists(ctx, reportedID)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", ErrUserNotFound
	}
	id, err := s.repo.CreateReport(ctx, reporterID, reportedID, reason, details)
	if err != nil {
		return "", err
	}
	if err := s.Block(ctx, reporterID, reportedID); err != nil {
		log.Printf(`{"event":"report_autoblock_failed","error":%q}`, err.Error())
	}
	log.Printf(`{"event":"report_created","report_id":%q,"reason":%q}`, id, reason)
	return id, nil
}

func ValidateReport(reporterID, reportedID, reason, details string) error {
	if reporterID == reportedID {
		return ErrSelfAction
	}
	if !slices.Contains(ReportReasons, reason) {
		return ErrInvalidReason
	}
	if utf8.RuneCountInString(details) > 1000 {
		return ErrDetailsLong
	}
	return nil
}
