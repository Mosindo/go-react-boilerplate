package moderation

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"example.com/api/internal/features/matches"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrSelfAction    = httpx.NewError(http.StatusBadRequest, "invalid_target", "you cannot block or report yourself")
	ErrUserNotFound  = httpx.NewError(http.StatusNotFound, "user_not_found", "member not found")
	ErrAlreadyReport = httpx.NewError(http.StatusConflict, "already_reported", "you already reported this member; our team will review it")
)

type ProfileSummaries interface {
	Summaries(ctx context.Context, viewerID string, ids []string) (map[string]profiles.Summary, error)
}

type Forgetter interface {
	ForgetUser(ctx context.Context, userID, otherUserID string)
}

type Service struct {
	repo      Repository
	profiles  ProfileSummaries
	forgetter Forgetter
	pub       realtime.Publisher
}

func NewService(repo Repository, profiles ProfileSummaries, forgetter Forgetter, pub realtime.Publisher) *Service {
	return &Service{repo: repo, profiles: profiles, forgetter: forgetter, pub: pub}
}

func normalizeTarget(actorID, targetID string) (string, error) {
	target := strings.ToLower(strings.TrimSpace(targetID))
	if target == actorID {
		return "", ErrSelfAction
	}
	return target, nil
}

func (s *Service) Block(ctx context.Context, actorID, targetID string) error {
	target, err := normalizeTarget(actorID, targetID)
	if err != nil {
		return err
	}
	removed, err := s.repo.Block(ctx, actorID, target)
	if err != nil {
		if errors.Is(err, ErrRepositoryUserNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	s.afterBlock(ctx, actorID, target, removed)
	return nil
}

func (s *Service) Unblock(ctx context.Context, actorID, targetID string) error {
	target, err := normalizeTarget(actorID, targetID)
	if err != nil {
		return err
	}
	if err := s.repo.Unblock(ctx, actorID, target); err != nil {
		if errors.Is(err, ErrRepositoryUserNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	return nil
}

func (s *Service) ListBlocks(ctx context.Context, actorID string) (BlocksResponse, error) {
	stored, err := s.repo.ListBlocks(ctx, actorID, 200)
	if err != nil {
		return BlocksResponse{}, err
	}
	ids := make([]string, 0, len(stored))
	for _, b := range stored {
		ids = append(ids, b.UserID)
	}
	summaries, err := s.profiles.Summaries(ctx, actorID, ids)
	if err != nil {
		return BlocksResponse{}, err
	}
	out := make([]BlockedUser, 0, len(stored))
	for _, b := range stored {
		summary, ok := summaries[b.UserID]
		if !ok {
			summary = profiles.Summary{ID: b.UserID, FirstName: "Membre"}
		}
		// The blocker does not need the blocked member's photos anymore.
		summary.Photo = nil
		out = append(out, BlockedUser{User: summary, BlockedAt: b.BlockedAt})
	}
	return BlocksResponse{Blocks: out}, nil
}

func (s *Service) Report(ctx context.Context, actorID string, req ReportRequest) error {
	target, err := normalizeTarget(actorID, req.UserID)
	if err != nil {
		return err
	}
	details := strings.TrimSpace(req.Details)
	if len([]rune(details)) > 1000 {
		return httpx.NewError(http.StatusBadRequest, "validation_error", "details must be at most 1000 characters")
	}
	removed, err := s.repo.Report(ctx, actorID, target, req.Reason, details)
	if err != nil {
		switch {
		case errors.Is(err, ErrRepositoryUserNotFound):
			return ErrUserNotFound
		case errors.Is(err, ErrRepositoryAlreadyPending):
			return ErrAlreadyReport
		}
		return err
	}
	s.afterBlock(ctx, actorID, target, removed)
	return nil
}

func (s *Service) afterBlock(ctx context.Context, actorID, targetID string, removed *matches.RemovedMatch) {
	if removed != nil {
		matches.PublishRemoval(s.pub, actorID, *removed)
	}
	s.forgetter.ForgetUser(ctx, actorID, targetID)
}
