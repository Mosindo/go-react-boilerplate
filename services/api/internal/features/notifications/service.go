package notifications

import (
	"context"
	"errors"
	"log"

	apperr "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var ErrNotificationNotFound = apperr.NotFound("notification_not_found", "notification introuvable")

// PhotoResolver returns primary photo URLs for actors.
type PhotoResolver interface {
	PrimaryPhotoURLs(ctx context.Context, userIDs []string) (map[string]string, error)
}

type Service struct {
	repo      Repository
	photos    PhotoResolver
	publisher realtime.Publisher
}

func NewService(repo Repository, photos PhotoResolver, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, photos: photos, publisher: publisher}
}

// NotifyMatch records and pushes a "new match" notification. Failures are
// logged: the match itself already succeeded.
func (s *Service) NotifyMatch(ctx context.Context, userID, actorID, actorName, conversationID string) {
	n, err := s.repo.CreateMatch(ctx, userID, actorID, conversationID, "Nouveau match avec "+actorName+" !")
	s.deliver(ctx, userID, actorName, n, err)
}

// NotifyMessage refreshes the single unread "new message" notification of a
// conversation and pushes it.
func (s *Service) NotifyMessage(ctx context.Context, userID, actorID, actorName, conversationID string) {
	n, err := s.repo.UpsertMessage(ctx, userID, actorID, conversationID, actorName+" vous a envoyé un message")
	s.deliver(ctx, userID, actorName, n, err)
}

// ConversationRead clears message notifications once the thread is read.
func (s *Service) ConversationRead(ctx context.Context, userID, conversationID string) {
	if err := s.repo.MarkConversationRead(ctx, userID, conversationID); err != nil {
		log.Printf(`{"event":"notification_conversation_read_error","error":%q}`, err.Error())
	}
}

func (s *Service) deliver(ctx context.Context, userID, actorName string, n Notification, err error) {
	if err != nil {
		log.Printf(`{"event":"notification_create_error","error":%q}`, err.Error())
		return
	}
	if n.Actor != nil {
		n.Actor.FirstName = actorName
		s.attachPhotos(ctx, []Notification{n})
	}
	s.publisher.Publish(userID, realtime.Event{Type: realtime.EventNotificationAdded, Data: n})
}

func (s *Service) List(ctx context.Context, userID string, before *httpx.Cursor, limit int) (ListResponse, error) {
	items, err := s.repo.List(ctx, userID, before, limit)
	if err != nil {
		return ListResponse{}, err
	}
	unread, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return ListResponse{}, err
	}
	s.attachPhotos(ctx, items)
	resp := ListResponse{Notifications: items, UnreadCount: unread}
	if len(items) == limit {
		last := items[len(items)-1]
		cursor := httpx.EncodeCursor(last.CreatedAt, last.ID)
		resp.NextCursor = &cursor
	}
	return resp, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, id string) error {
	if err := s.repo.MarkRead(ctx, userID, id); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrNotificationNotFound
		}
		return err
	}
	return nil
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}

func (s *Service) attachPhotos(ctx context.Context, items []Notification) {
	ids := make([]string, 0, len(items))
	for _, n := range items {
		if n.Actor != nil {
			ids = append(ids, n.Actor.UserID)
		}
	}
	if len(ids) == 0 {
		return
	}
	urls, err := s.photos.PrimaryPhotoURLs(ctx, ids)
	if err != nil {
		log.Printf(`{"event":"notification_photos_error","error":%q}`, err.Error())
		return
	}
	for i := range items {
		if items[i].Actor != nil {
			if url, ok := urls[items[i].Actor.UserID]; ok {
				u := url
				items[i].Actor.PhotoURL = &u
			}
		}
	}
}
