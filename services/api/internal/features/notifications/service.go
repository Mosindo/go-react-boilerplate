package notifications

import (
	"context"
	"log"
	"unicode/utf8"

	"example.com/api/internal/platform/realtime"
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

// List returns one page plus whether more items exist.
func (s *Service) List(ctx context.Context, userID string, limit, offset int) ([]Notification, bool, error) {
	items, err := s.repo.List(ctx, userID, limit+1, offset)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	return items, hasMore, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, notificationID string) (Notification, error) {
	return s.repo.MarkRead(ctx, userID, notificationID)
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}

func (s *Service) Badges(ctx context.Context, userID string) (Badges, error) {
	return s.repo.Badges(ctx, userID)
}

// MatchCreated notifies both users of a new mutual match.
func (s *Service) MatchCreated(ctx context.Context, matchID string, userIDs [2]string, firstNames [2]string) {
	for i, userID := range userIDs {
		other := firstNames[1-i]
		n, err := s.repo.Create(ctx, userID, TypeMatch, "Nouveau match", "Vous et "+other+" vous plaisez mutuellement.", &matchID)
		if err != nil {
			log.Printf(`{"event":"notification_create_error","error":%q}`, err.Error())
			continue
		}
		s.publisher.Publish(ctx, []string{userID}, realtime.Event{Type: "notification.new", Data: n})
	}
}

// MessageReceived records (or refreshes) the unread message notification.
func (s *Service) MessageReceived(ctx context.Context, recipientID, matchID, senderName, body string) {
	preview := body
	if utf8.RuneCountInString(preview) > 80 {
		preview = string([]rune(preview)[:80]) + "…"
	}
	n, err := s.repo.UpsertUnreadMessage(ctx, recipientID, matchID, "Message de "+senderName, preview)
	if err != nil {
		log.Printf(`{"event":"notification_upsert_error","error":%q}`, err.Error())
		return
	}
	s.publisher.Publish(ctx, []string{recipientID}, realtime.Event{Type: "notification.new", Data: n})
}

func (s *Service) ConversationRead(ctx context.Context, userID, matchID string) {
	if err := s.repo.MarkMatchMessagesRead(ctx, userID, matchID); err != nil {
		log.Printf(`{"event":"notification_mark_read_error","error":%q}`, err.Error())
	}
}
