package safety

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var ErrSelf = errors.New("cannot target yourself")

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

func normalizeTarget(userID, target string) (string, error) {
	target = strings.ToLower(strings.TrimSpace(target))
	if !httpx.IsUUID(target) {
		return "", httpx.NewValidationError("userId", "invalid")
	}
	if target == userID {
		return "", ErrSelf
	}
	return target, nil
}

func (s *Service) notifyRemoved(conversationID string, userIDs ...string) {
	if conversationID == "" {
		return
	}
	for _, id := range userIDs {
		s.publisher.Publish(id, realtime.Event{
			Type: realtime.EventConversationRemoved,
			Data: map[string]string{"conversationId": conversationID},
		})
	}
}

func (s *Service) Block(ctx context.Context, userID, target string) error {
	target, err := normalizeTarget(userID, target)
	if err != nil {
		return err
	}
	conversationID, err := s.repo.Block(ctx, userID, target)
	if err != nil {
		return err
	}
	s.notifyRemoved(conversationID, userID, target)
	return nil
}

func (s *Service) Unblock(ctx context.Context, userID, target string) error {
	target, err := normalizeTarget(userID, target)
	if err != nil {
		return err
	}
	return s.repo.Unblock(ctx, userID, target)
}

func (s *Service) ListBlocks(ctx context.Context, userID string) ([]BlockedUser, error) {
	list, err := s.repo.ListBlocks(ctx, userID)
	if list == nil {
		list = []BlockedUser{}
	}
	return list, err
}

func (s *Service) Report(ctx context.Context, userID string, req ReportRequest) (string, error) {
	target, err := normalizeTarget(userID, req.UserID)
	if err != nil {
		return "", err
	}
	reason := strings.TrimSpace(req.Reason)
	if !slices.Contains(Reasons, reason) {
		return "", httpx.NewValidationError("reason", "invalid")
	}
	details := strings.TrimSpace(strings.ToValidUTF8(req.Details, ""))
	if utf8.RuneCountInString(details) > MaxDetailsRunes {
		return "", httpx.NewValidationError("details", "must be at most 1000 characters")
	}
	reportID, conversationID, err := s.repo.Report(ctx, userID, target, reason, details, ReviewThreshold)
	if err != nil {
		return "", err
	}
	s.notifyRemoved(conversationID, userID, target)
	return reportID, nil
}
