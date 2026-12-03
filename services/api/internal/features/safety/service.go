package safety

import (
	"context"
	"errors"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

const MaxDetailsRunes = 1000

var ErrDetailsTooLong = errors.New("report details too long")

type ProfileLoader interface {
	PublicProfiles(ctx context.Context, viewerID string, ids []string) (map[string]profiles.PublicProfile, error)
}

type Service struct {
	repo      Repository
	profiles  ProfileLoader
	publisher realtime.Publisher
}

func NewService(repo Repository, loader ProfileLoader, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, profiles: loader, publisher: publisher}
}

// notifyRemoved hides the conversation on both sides without telling the
// blocked member that they were blocked (it looks like an unmatch).
func (s *Service) notifyRemoved(userID, otherID, matchID string) {
	if matchID == "" {
		return
	}
	ev := realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": matchID}}
	s.publisher.Publish(userID, ev)
	s.publisher.Publish(otherID, ev)
}

func (s *Service) Block(ctx context.Context, userID, targetID string) error {
	if userID == targetID {
		return ErrSelf
	}
	matchID, err := s.repo.Block(ctx, userID, targetID)
	if err != nil {
		return err
	}
	s.notifyRemoved(userID, targetID, matchID)
	return nil
}

func (s *Service) Unblock(ctx context.Context, userID, targetID string) error {
	return s.repo.Unblock(ctx, userID, targetID)
}

func (s *Service) ListBlocks(ctx context.Context, userID string) ([]BlockedUser, error) {
	rows, err := s.repo.ListBlocks(ctx, userID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.UserID)
	}
	loaded, err := s.profiles.PublicProfiles(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]BlockedUser, 0, len(rows))
	for _, r := range rows {
		item := BlockedUser{UserID: r.UserID, FirstName: "Membre", BlockedAt: r.BlockedAt}
		if p, ok := loaded[r.UserID]; ok {
			item.FirstName = p.FirstName
			if len(p.Photos) > 0 {
				url := p.Photos[0].URL
				item.PhotoURL = &url
			}
		}
		out = append(out, item)
	}
	return out, nil
}

func (s *Service) Report(ctx context.Context, userID string, req ReportRequest) error {
	if userID == req.UserID {
		return ErrSelf
	}
	details, ok := profiles.NormalizeText(req.Details, MaxDetailsRunes)
	if !ok {
		return ErrDetailsTooLong
	}
	matchID, err := s.repo.Report(ctx, userID, req.UserID, req.Reason, details)
	if err != nil {
		return err
	}
	s.notifyRemoved(userID, req.UserID, matchID)
	return nil
}
