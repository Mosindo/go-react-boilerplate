package safety

import (
	"context"
	"errors"
	"log"

	"example.com/api/internal/features/profiles"
)

var (
	ErrSelfTarget     = errors.New("you cannot target yourself")
	ErrDetailsTooLong = errors.New("details are limited to 1000 characters")
)

type URLSigner interface {
	URL(key string) string
}

type Publisher interface {
	Publish(userID string, eventType string, data any)
}

type Service struct {
	repo      Repository
	signer    URLSigner
	publisher Publisher
}

func NewService(repo Repository, signer URLSigner, publisher Publisher) *Service {
	return &Service{repo: repo, signer: signer, publisher: publisher}
}

func (s *Service) Block(ctx context.Context, blockerID, blockedID string) error {
	if blockerID == blockedID {
		return ErrSelfTarget
	}
	matchID, err := s.repo.Block(ctx, blockerID, blockedID)
	if err != nil {
		return err
	}
	s.matchRemoved(matchID, blockerID, blockedID)
	return nil
}

func (s *Service) Unblock(ctx context.Context, blockerID, blockedID string) error {
	return s.repo.Unblock(ctx, blockerID, blockedID)
}

func (s *Service) ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, error) {
	rows, err := s.repo.ListBlocks(ctx, blockerID)
	if err != nil {
		return nil, err
	}
	out := make([]BlockedUser, 0, len(rows))
	for _, r := range rows {
		b := BlockedUser{UserID: r.UserID, FirstName: r.FirstName, BlockedAt: r.BlockedAt}
		if r.PhotoKey != nil {
			b.PhotoURL = s.signer.URL(*r.PhotoKey)
		}
		out = append(out, b)
	}
	return out, nil
}

func (s *Service) Report(ctx context.Context, reporterID, reportedID, reason, details string) (ReportResponse, error) {
	if reporterID == reportedID {
		return ReportResponse{}, ErrSelfTarget
	}
	cleaned, ok := profiles.CleanText(details, 1000, true)
	if !ok {
		return ReportResponse{}, ErrDetailsTooLong
	}
	reportID, matchID, err := s.repo.Report(ctx, reporterID, reportedID, reason, cleaned)
	if err != nil {
		return ReportResponse{}, err
	}
	log.Printf(`{"event":"report_created","report_id":%q,"reason":%q}`, reportID, reason)
	s.matchRemoved(matchID, reporterID, reportedID)
	return ReportResponse{ReportID: reportID, Blocked: true}, nil
}

func (s *Service) matchRemoved(matchID, a, b string) {
	if matchID == "" || s.publisher == nil {
		return
	}
	payload := map[string]string{"matchId": matchID}
	s.publisher.Publish(a, "match.removed", payload)
	s.publisher.Publish(b, "match.removed", payload)
}
