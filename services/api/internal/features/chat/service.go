package chat

import (
	"context"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/features/profiles"
	platformerrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var (
	// Non-members get a 404, never a 403, so conversation ids cannot be probed.
	ErrConversationNotFound = platformerrors.NotFound("conversation_not_found", "conversation not found")
	ErrInvalidMessage       = platformerrors.Invalid("invalid_message", "message must contain 1 to 2000 characters")
	ErrInvalidCursor        = platformerrors.Invalid("invalid_pagination", "invalid pagination cursor")
)

type CardLoader interface {
	Cards(ctx context.Context, viewerID string, userIDs []string) (map[string]profiles.Card, error)
}

type Notifier interface {
	NotifyMessage(ctx context.Context, userID, conversationID, senderFirstName string)
	MarkConversationRead(ctx context.Context, userID, conversationID string)
}

type Service struct {
	repo      Repository
	cards     CardLoader
	notifier  Notifier
	publisher realtime.Publisher
}

func NewService(repo Repository, cards CardLoader, notifier Notifier, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, cards: cards, notifier: notifier, publisher: publisher}
}

// encodeCursor / decodeCursor build an opaque "<unix nanos>_<uuid>" cursor.
func encodeCursor(c storedConversation) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(c.ActivityAt.UnixNano(), 10) + "_" + c.ID))
}

func decodeCursor(raw string) (*conversationCursor, error) {
	if raw == "" {
		return nil, nil
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, ErrInvalidCursor
	}
	nanos, id, ok := strings.Cut(string(decoded), "_")
	n, err := strconv.ParseInt(nanos, 10, 64)
	if !ok || err != nil || !httpx.IsUUID(id) {
		return nil, ErrInvalidCursor
	}
	return &conversationCursor{ActivityAt: time.Unix(0, n), ID: id}, nil
}

func (s *Service) ListConversations(ctx context.Context, userID, rawCursor string, limit int) (ConversationsResponse, error) {
	before, err := decodeCursor(rawCursor)
	if err != nil {
		return ConversationsResponse{}, err
	}
	stored, err := s.repo.ListConversations(ctx, userID, before, limit+1)
	if err != nil {
		return ConversationsResponse{}, err
	}
	resp := ConversationsResponse{}
	if len(stored) > limit {
		stored = stored[:limit]
		cursor := encodeCursor(stored[limit-1])
		resp.NextCursor = &cursor
	}
	resp.Conversations, err = s.enrich(ctx, userID, stored)
	return resp, err
}

func (s *Service) GetConversation(ctx context.Context, userID, conversationID string) (Conversation, error) {
	stored, err := s.repo.GetConversation(ctx, userID, conversationID)
	if errors.Is(err, errRepoNotFound) {
		return Conversation{}, ErrConversationNotFound
	}
	if err != nil {
		return Conversation{}, err
	}
	list, err := s.enrich(ctx, userID, []storedConversation{stored})
	if err != nil {
		return Conversation{}, err
	}
	return list[0], nil
}

// enrich attaches the other member's name and main photo (one batch query).
func (s *Service) enrich(ctx context.Context, userID string, stored []storedConversation) ([]Conversation, error) {
	ids := make([]string, 0, len(stored))
	for _, c := range stored {
		ids = append(ids, c.OtherUserID)
	}
	cards, err := s.cards.Cards(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Conversation, 0, len(stored))
	for _, c := range stored {
		user := ConversationUser{UserID: c.OtherUserID, FirstName: "Membre"}
		if card, ok := cards[c.OtherUserID]; ok {
			user.FirstName = card.FirstName
			user.Age = card.Age
			if len(card.Photos) > 0 {
				url := card.Photos[0].URL
				user.PhotoURL = &url
			}
		}
		out = append(out, Conversation{
			ID:          c.ID,
			MatchID:     c.MatchID,
			MatchedAt:   c.MatchedAt,
			User:        user,
			LastMessage: c.LastMessage,
			UnreadCount: c.UnreadCount,
		})
	}
	return out, nil
}

func (s *Service) ListMessages(ctx context.Context, userID, conversationID, beforeID string, limit int) (MessagesResponse, error) {
	p, err := s.authorize(ctx, userID, conversationID)
	if err != nil {
		return MessagesResponse{}, err
	}
	messages, err := s.repo.ListMessages(ctx, conversationID, p.ClearedAt, beforeID, limit+1)
	if err != nil {
		return MessagesResponse{}, err
	}
	resp := MessagesResponse{OtherLastReadAt: p.OtherLastReadAt}
	if len(messages) > limit {
		messages = messages[:limit]
		resp.HasMore = true
	}
	// Repository returns newest first; clients render oldest first.
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}
	resp.Messages = messages
	return resp, nil
}

func (s *Service) SendMessage(ctx context.Context, userID, conversationID string, in SendMessageInput) (Message, error) {
	body, err := normalizeBody(in.Body)
	if err != nil {
		return Message{}, err
	}
	p, err := s.authorize(ctx, userID, conversationID)
	if err != nil {
		return Message{}, err
	}
	var clientID *string
	if in.ClientMessageID != "" {
		id := strings.ToLower(in.ClientMessageID)
		clientID = &id
	}
	msg, created, err := s.repo.CreateMessage(ctx, conversationID, userID, body, clientID)
	if errors.Is(err, errRepoNotFound) {
		return Message{}, ErrConversationNotFound
	}
	if err != nil {
		return Message{}, err
	}
	if created {
		event := realtime.Event{Type: "message.new", Data: msg}
		s.publisher.Publish(p.OtherUserID, event)
		s.publisher.Publish(userID, event) // other devices of the sender
		senderName := "Votre match"
		if cards, err := s.cards.Cards(ctx, p.OtherUserID, []string{userID}); err == nil {
			if card, ok := cards[userID]; ok {
				senderName = card.FirstName
			}
		}
		s.notifier.NotifyMessage(ctx, p.OtherUserID, conversationID, senderName)
	}
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, conversationID string) error {
	p, err := s.authorize(ctx, userID, conversationID)
	if err != nil {
		return err
	}
	readAt, err := s.repo.MarkRead(ctx, userID, conversationID)
	if errors.Is(err, errRepoNotFound) {
		return ErrConversationNotFound
	}
	if err != nil {
		return err
	}
	s.notifier.MarkConversationRead(ctx, userID, conversationID)
	s.publisher.Publish(p.OtherUserID, realtime.Event{Type: "conversation.read", Data: ReadEvent{ConversationID: conversationID, UserID: userID, ReadAt: readAt}})
	return nil
}

// Clear hides the history for the current user only (local deletion).
func (s *Service) Clear(ctx context.Context, userID, conversationID string) error {
	if err := s.repo.Clear(ctx, userID, conversationID); err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrConversationNotFound
		}
		return err
	}
	s.notifier.MarkConversationRead(ctx, userID, conversationID)
	return nil
}

func (s *Service) authorize(ctx context.Context, userID, conversationID string) (participants, error) {
	p, err := s.repo.Participants(ctx, userID, conversationID)
	if errors.Is(err, errRepoNotFound) {
		return participants{}, ErrConversationNotFound
	}
	return p, err
}

func normalizeBody(body string) (string, error) {
	body = strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n"))
	if body == "" || utf8.RuneCountInString(body) > MaxMessageRunes {
		return "", ErrInvalidMessage
	}
	for _, r := range body {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return "", ErrInvalidMessage
		}
	}
	return body, nil
}
