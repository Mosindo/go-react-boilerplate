package chat

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/features/profiles"
	apperr "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrConversationNotFound = apperr.NotFound("conversation_not_found", "conversation introuvable")
	ErrEmptyMessage         = apperr.BadRequest("empty_message", "le message est vide")
	ErrMessageTooLong       = apperr.BadRequest("message_too_long", "message trop long (2000 caractères maximum)")
)

type PhotoResolver interface {
	PrimaryPhotoURLs(ctx context.Context, userIDs []string) (map[string]string, error)
}

type Notifier interface {
	NotifyMessage(ctx context.Context, userID, actorID, actorName, conversationID string)
	ConversationRead(ctx context.Context, userID, conversationID string)
}

type Service struct {
	repo      Repository
	photos    PhotoResolver
	notifier  Notifier
	publisher realtime.Publisher
	now       func() time.Time
}

func NewService(repo Repository, photos PhotoResolver, notifier Notifier, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, photos: photos, notifier: notifier, publisher: publisher, now: time.Now}
}

func (s *Service) List(ctx context.Context, userID string, limit, offset int) ([]Conversation, error) {
	rows, err := s.repo.ListConversations(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return s.decorate(ctx, rows)
}

func (s *Service) Get(ctx context.Context, userID, conversationID string) (Conversation, error) {
	row, err := s.repo.GetConversation(ctx, userID, conversationID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return Conversation{}, ErrConversationNotFound
		}
		return Conversation{}, err
	}
	out, err := s.decorate(ctx, []conversationRow{row})
	if err != nil {
		return Conversation{}, err
	}
	return out[0], nil
}

func (s *Service) Messages(ctx context.Context, userID, conversationID string, before *httpx.Cursor, limit int) (MessagesResponse, error) {
	m, err := s.member(ctx, userID, conversationID)
	if err != nil {
		return MessagesResponse{}, err
	}
	list, err := s.repo.ListMessages(ctx, conversationID, m.ClearedAt, before, limit)
	if err != nil {
		return MessagesResponse{}, err
	}
	resp := MessagesResponse{Messages: list, OtherLastReadAt: m.OtherReadAt}
	if len(list) == limit {
		cursor := httpx.EncodeCursor(list[0].CreatedAt, list[0].ID)
		resp.NextCursor = &cursor
	}
	return resp, nil
}

// Send stores a message, pushes it in real time to both members and
// refreshes the recipient's notification.
func (s *Service) Send(ctx context.Context, userID, conversationID, body string) (Message, error) {
	text, err := NormalizeMessage(body)
	if err != nil {
		return Message{}, err
	}
	m, err := s.member(ctx, userID, conversationID)
	if err != nil {
		return Message{}, err
	}
	msg, err := s.repo.InsertMessage(ctx, conversationID, userID, text)
	if err != nil {
		return Message{}, err
	}
	event := realtime.Event{Type: realtime.EventMessageCreated, Data: msg}
	s.publisher.Publish(m.OtherUserID, event)
	s.publisher.Publish(userID, event)

	name, err := s.repo.FirstName(ctx, userID)
	if err == nil {
		s.notifier.NotifyMessage(ctx, m.OtherUserID, userID, name, conversationID)
	}
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, conversationID string) error {
	m, err := s.member(ctx, userID, conversationID)
	if err != nil {
		return err
	}
	at, err := s.repo.MarkRead(ctx, userID, conversationID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrConversationNotFound
		}
		return err
	}
	s.notifier.ConversationRead(ctx, userID, conversationID)
	event := realtime.Event{Type: realtime.EventConversationRead, Data: ReadEvent{ConversationID: conversationID, ReaderID: userID, ReadAt: at}}
	s.publisher.Publish(m.OtherUserID, event)
	s.publisher.Publish(userID, event)
	return nil
}

// Hide removes the conversation from the user's list only ("delete for
// me"). It comes back if the other member writes again.
func (s *Service) Hide(ctx context.Context, userID, conversationID string) error {
	if err := s.repo.Hide(ctx, userID, conversationID); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrConversationNotFound
		}
		return err
	}
	s.notifier.ConversationRead(ctx, userID, conversationID)
	return nil
}

func (s *Service) member(ctx context.Context, userID, conversationID string) (membership, error) {
	m, err := s.repo.Membership(ctx, userID, conversationID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return membership{}, ErrConversationNotFound
		}
		return membership{}, err
	}
	return m, nil
}

func (s *Service) decorate(ctx context.Context, rows []conversationRow) ([]Conversation, error) {
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.Other.UserID
	}
	urls, err := s.photos.PrimaryPhotoURLs(ctx, ids)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := make([]Conversation, len(rows))
	for i, r := range rows {
		c := r.Conversation
		c.Other.Age = profiles.AgeOn(r.OtherBirthdate, now)
		if url, ok := urls[c.Other.UserID]; ok {
			u := url
			c.Other.PhotoURL = &u
		}
		out[i] = c
	}
	return out, nil
}

// NormalizeMessage trims a message, removes control characters (keeping
// line breaks) and enforces the length limit.
func NormalizeMessage(body string) (string, error) {
	var b strings.Builder
	for _, r := range strings.TrimSpace(body) {
		if r == '\n' || !unicode.IsControl(r) {
			b.WriteRune(r)
		}
	}
	text := strings.TrimSpace(b.String())
	if text == "" {
		return "", ErrEmptyMessage
	}
	if utf8.RuneCountInString(text) > MaxMessageRunes {
		return "", ErrMessageTooLong
	}
	return text, nil
}
