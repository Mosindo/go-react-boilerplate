package safety

import (
	"context"
	"errors"
	"log"
	"strings"
	"unicode/utf8"

	"example.com/api/internal/platform/realtime"
)

var (
	ErrSelfAction     = errors.New("you cannot do this to yourself")
	ErrUserNotFound   = errors.New("user not found")
	ErrInvalidReason  = errors.New("invalid report reason")
	ErrDetailsTooLong = errors.New("details too long (max 1000 characters)")
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, pub realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: pub}
}

func (s *Service) Block(ctx context.Context, blockerID, blockedID string) error {
	blockedID = strings.ToLower(blockedID)
	if blockerID == blockedID {
		return ErrSelfAction
	}
	matchID, err := s.repo.Block(ctx, blockerID, blockedID)
	if errors.Is(err, errUserMissing) {
		return ErrUserNotFound
	}
	if err != nil {
		return err
	}
	if matchID != nil {
		s.publisher.Publish(ctx, []string{blockerID, blockedID}, realtime.Event{Type: "match.ended", Data: map[string]string{"matchId": *matchID}})
	}
	return nil
}

func (s *Service) Unblock(ctx context.Context, blockerID, blockedID string) error {
	return s.repo.Unblock(ctx, blockerID, strings.ToLower(blockedID))
}

func (s *Service) List(ctx context.Context, blockerID string, limit, offset int) ([]BlockedUser, error) {
	return s.repo.List(ctx, blockerID, limit, offset)
}

func ValidReason(reason string) bool {
	for _, r := range ReportReasons {
		if r == reason {
			return true
		}
	}
	return false
}

// Report files a moderation report and always blocks the reported user, so
// the reporter is protected immediately.
func (s *Service) Report(ctx context.Context, reporterID, reportedID, reason, details string) error {
	reportedID = strings.ToLower(reportedID)
	if reporterID == reportedID {
		return ErrSelfAction
	}
	if !ValidReason(reason) {
		return ErrInvalidReason
	}
	details = strings.TrimSpace(details)
	if utf8.RuneCountInString(details) > 1000 {
		return ErrDetailsTooLong
	}
	if err := s.repo.Report(ctx, reporterID, reportedID, reason, details); err != nil {
		if errors.Is(err, errUserMissing) {
			return ErrUserNotFound
		}
		return err
	}
	log.Printf(`{"event":"report_created","reason":%q}`, reason)
	return s.Block(ctx, reporterID, reportedID)
}
