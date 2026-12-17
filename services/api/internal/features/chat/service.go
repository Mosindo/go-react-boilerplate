package chat

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrConversationNotFound = httpx.NewError(http.StatusNotFound, "conversation_not_found", "conversation not found")
	ErrEmptyMessage         = httpx.NewError(http.StatusBadRequest, "validation_error", "message cannot be empty")
	ErrMessageTooLong       = httpx.NewError(http.StatusBadRequest, "validation_error", "message must be at most 2000 characters")
	ErrInvalidCursor        = httpx.NewError(http.StatusBadRequest, "invalid_cursor", "invalid cursor")
)

type ProfileSummaries interface {
	Summaries(ctx context.Context, viewerID string, ids []string) (map[string]profiles.Summary, error)
}

type Notifier interface {
	Notify(ctx context.Context, n notifications.NewNotification)
	MarkConversationRead(ctx context.Context, userID, conversationID string)
}

type Service struct {
	repo     Repository
	profiles ProfileSummaries
	notifier Notifier
	pub      realtime.Publisher
}

func NewService(repo Repository, profiles ProfileSummaries, notifier Notifier, pub realtime.Publisher) *Service {
	return &Service{repo: repo, profiles: profiles, notifier: notifier, pub: pub}
}

func parseCursor(raw string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return nil, ErrInvalidCursor
	}
	return &t, nil
}

func formatCursor(t time.Time) *string {
	s := t.UTC().Format(time.RFC3339Nano)
	return &s
}

func (s *Service) List(ctx context.Context, userID, cursor string, limit int) (ConversationsResponse, error) {
	before, err := parseCursor(cursor)
	if err != nil {
		return ConversationsResponse{}, err
	}
	stored, err := s.repo.List(ctx, userID, before, limit)
	if err != nil {
		return ConversationsResponse{}, err
	}
	conversations, err := s.decorate(ctx, userID, stored)
	if err != nil {
		return ConversationsResponse{}, err
	}
	unread, err := s.repo.CountUnreadConversations(ctx, userID)
	if err != nil {
		return ConversationsResponse{}, err
	}
	resp := ConversationsResponse{Conversations: conversations, UnreadConversations: unread}
	if len(stored) == limit {
		resp.NextCursor = formatCursor(stored[len(stored)-1].ActivityAt)
	}
	return resp, nil
}

func (s *Service) Get(ctx context.Context, userID, conversationID string) (Conversation, error) {
	stored, err := s.repo.Get(ctx, userID, conversationID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return Conversation{}, ErrConversationNotFound
		}
		return Conversation{}, err
	}
	list, err := s.decorate(ctx, userID, []StoredConversation{stored})
	if err != nil {
		return Conversation{}, err
	}
	return list[0], nil
}

func (s *Service) decorate(ctx context.Context, userID string, stored []StoredConversation) ([]Conversation, error) {
	ids := make([]string, 0, len(stored))
	for _, c := range stored {
		ids = append(ids, c.OtherUserID)
	}
	summaries, err := s.profiles.Summaries(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Conversation, 0, len(stored))
	for _, c := range stored {
		user, ok := summaries[c.OtherUserID]
		if !ok {
			user = profiles.Summary{ID: c.OtherUserID}
		}
		out = append(out, Conversation{
			ID: c.ID, MatchID: c.MatchID, User: user, LastMessage: c.LastMessage,
			UnreadCount: c.UnreadCount, OtherLastReadAt: c.OtherLastReadAt,
			CreatedAt: c.CreatedAt, ActivityAt: c.ActivityAt,
		})
	}
	return out, nil
}

func (s *Service) Messages(ctx context.Context, userID, conversationID, cursor string, limit int) (MessagesResponse, error) {
	membership, err := s.membership(ctx, userID, conversationID)
	if err != nil {
		return MessagesResponse{}, err
	}
	before, err := parseCursor(cursor)
	if err != nil {
		return MessagesResponse{}, err
	}
	messages, err := s.repo.Messages(ctx, conversationID, membership.ClearedAt, before, limit)
	if err != nil {
		return MessagesResponse{}, err
	}
	resp := MessagesResponse{Messages: messages, OtherLastReadAt: membership.OtherLastRead}
	if len(messages) == limit {
		resp.NextCursor = formatCursor(messages[len(messages)-1].CreatedAt)
	}
	return resp, nil
}

// NormalizeMessage trims the body and strips control characters other than
// newlines and tabs.
func NormalizeMessage(body string) (string, error) {
	cleaned := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, body)
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return "", ErrEmptyMessage
	}
	if utf8.RuneCountInString(cleaned) > MaxMessageRunes {
		return "", ErrMessageTooLong
	}
	return cleaned, nil
}

func (s *Service) Send(ctx context.Context, userID, conversationID string, req SendMessageRequest) (Message, error) {
	body, err := NormalizeMessage(req.Body)
	if err != nil {
		return Message{}, err
	}
	membership, err := s.membership(ctx, userID, conversationID)
	if err != nil {
		return Message{}, err
	}
	msg, err := s.repo.Insert(ctx, conversationID, userID, body)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return Message{}, ErrConversationNotFound
		}
		return Message{}, err
	}
	msg.ClientID = req.ClientID

	event := realtime.Event{Type: "message.new", Data: msg}
	s.pub.Publish(membership.OtherUserID, realtime.Event{Type: "message.new", Data: Message{
		ID: msg.ID, ConversationID: msg.ConversationID, SenderID: msg.SenderID, Body: msg.Body, CreatedAt: msg.CreatedAt,
	}})
	s.pub.Publish(userID, event) // sync the sender's other devices

	name := "Ton match"
	if summaries, err := s.profiles.Summaries(ctx, membership.OtherUserID, []string{userID}); err == nil {
		if sender, ok := summaries[userID]; ok && sender.FirstName != "" {
			name = sender.FirstName
		}
	} else {
		log.Printf(`{"event":"message_sender_summary_failed","error":%q}`, err.Error())
	}
	s.notifier.Notify(ctx, notifications.NewNotification{
		UserID: membership.OtherUserID, Type: notifications.TypeMessage,
		Title: "Nouveau message", Body: name + " t'a envoyé un message.",
		Data:      map[string]string{"conversationId": conversationID, "userId": userID},
		DedupeKey: "conversationId",
	})
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, conversationID string) error {
	membership, err := s.membership(ctx, userID, conversationID)
	if err != nil {
		return err
	}
	readAt, err := s.repo.MarkRead(ctx, userID, conversationID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrConversationNotFound
		}
		return err
	}
	payload := map[string]any{"conversationId": conversationID, "userId": userID, "readAt": readAt}
	s.pub.Publish(membership.OtherUserID, realtime.Event{Type: "conversation.read", Data: payload})
	s.pub.Publish(userID, realtime.Event{Type: "conversation.read", Data: payload})
	s.notifier.MarkConversationRead(ctx, userID, conversationID)
	return nil
}

func (s *Service) Clear(ctx context.Context, userID, conversationID string) error {
	if err := s.repo.Clear(ctx, userID, conversationID); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return ErrConversationNotFound
		}
		return err
	}
	return nil
}

func (s *Service) membership(ctx context.Context, userID, conversationID string) (Membership, error) {
	m, err := s.repo.Membership(ctx, userID, conversationID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return Membership{}, ErrConversationNotFound
		}
		return Membership{}, err
	}
	return m, nil
}
