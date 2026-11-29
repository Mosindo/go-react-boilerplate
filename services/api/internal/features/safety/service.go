package safety

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/features/photos"
	"example.com/api/internal/platform/realtime"
)

const maxReportDetailsRunes = 1000

// PhotoViews is the subset of the photos service used for the block list.
type PhotoViews interface {
	ViewsForUsers(ctx context.Context, userIDs []string) (map[string][]photos.View, error)
}

type Service struct {
	repo      Repository
	photos    PhotoViews
	publisher realtime.Publisher
}

func NewService(repo Repository, photoViews PhotoViews, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, photos: photoViews, publisher: publisher}
}

func (s *Service) announceEnded(userID, otherID string, ended *EndedMatch) {
	if ended == nil {
		return
	}
	payload := map[string]string{"matchId": ended.MatchID, "conversationId": ended.ConversationID}
	s.publisher.Publish(userID, realtime.Event{Type: realtime.EventMatchEnded, Data: payload})
	s.publisher.Publish(otherID, realtime.Event{Type: realtime.EventMatchEnded, Data: payload})
}

func (s *Service) Block(ctx context.Context, userID, targetID string) error {
	ended, err := s.repo.Block(ctx, userID, targetID)
	if err != nil {
		return err
	}
	s.announceEnded(userID, targetID, ended)
	return nil
}

func (s *Service) Unblock(ctx context.Context, userID, targetID string) error {
	return s.repo.Unblock(ctx, userID, targetID)
}

func (s *Service) Blocks(ctx context.Context, userID string, limit, offset int) ([]BlockedUser, error) {
	rows, err := s.repo.ListBlocks(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.UserID
	}
	views, err := s.photos.ViewsForUsers(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]BlockedUser, 0, len(rows))
	for _, r := range rows {
		b := BlockedUser{UserID: r.UserID, FirstName: r.FirstName, BlockedAt: r.BlockedAt}
		if list := views[r.UserID]; len(list) > 0 {
			main := list[0]
			b.Photo = &main
		}
		out = append(out, b)
	}
	return out, nil
}

func (s *Service) Report(ctx context.Context, userID, targetID, reason, details string) (ReportResponse, error) {
	cleaned := strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, details))
	if utf8.RuneCountInString(cleaned) > maxReportDetailsRunes {
		cleaned = string([]rune(cleaned)[:maxReportDetailsRunes])
	}
	id, ended, err := s.repo.Report(ctx, userID, targetID, reason, cleaned)
	if err != nil {
		return ReportResponse{}, err
	}
	s.announceEnded(userID, targetID, ended)
	return ReportResponse{ID: id, Blocked: true}, nil
}
