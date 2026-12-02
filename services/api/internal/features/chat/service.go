package chat

import (
	"context"
	"errors"
	"strings"
	"unicode"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrConversationNotFound = apperr.NotFound("conversation_not_found", "Conversation introuvable.")
	ErrEmptyMessage         = apperr.BadRequest("empty_message", "Le message est vide.")
	ErrMessageTooLong       = apperr.BadRequest("message_too_long", "Le message ne peut pas dépasser 2000 caractères.")
	ErrInvalidCursor        = apperr.BadRequest("invalid_cursor", "Pagination invalide.")
)

type CardLoader interface {
	Cards(ctx context.Context, viewerID string, userIDs []string) ([]profiles.PublicProfile, error)
}

type Service struct {
	repo      Repository
	cards     CardLoader
	publisher realtime.Publisher
}

func NewService(repo Repository, cards CardLoader, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, cards: cards, publisher: publisher}
}

func (s *Service) List(ctx context.Context, userID, rawCursor string, limit int) (ConversationsResponse, error) {
	cursor, err := httpx.DecodeCursor(rawCursor)
	if err != nil {
		return ConversationsResponse{}, ErrInvalidCursor
	}
	stored, err := s.repo.ListConversations(ctx, userID, cursor, limit, "")
	if err != nil {
		return ConversationsResponse{}, err
	}
	convs, err := s.hydrate(ctx, userID, stored)
	if err != nil {
		return ConversationsResponse{}, err
	}
	out := ConversationsResponse{Conversations: convs}
	if len(stored) == limit {
		last := stored[len(stored)-1]
		out.NextCursor = httpx.EncodeCursor(last.SortAt, last.ID)
	}
	return out, nil
}

func (s *Service) Get(ctx context.Context, userID, conversationID string) (Conversation, error) {
	stored, err := s.repo.ListConversations(ctx, userID, nil, 1, conversationID)
	if err != nil {
		return Conversation{}, err
	}
	convs, err := s.hydrate(ctx, userID, stored)
	if err != nil {
		return Conversation{}, err
	}
	if len(convs) == 0 {
		return Conversation{}, ErrConversationNotFound
	}
	return convs[0], nil
}

func (s *Service) hydrate(ctx context.Context, userID string, stored []storedConversation) ([]Conversation, error) {
	ids := make([]string, len(stored))
	for i, c := range stored {
		ids[i] = c.PeerUserID
	}
	cards, err := s.cards.Cards(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]profiles.PublicProfile, len(cards))
	for _, c := range cards {
		byID[c.UserID] = c
	}
	out := make([]Conversation, 0, len(stored))
	for _, c := range stored {
		peer, ok := byID[c.PeerUserID]
		if !ok {
			continue
		}
		out = append(out, Conversation{
			ID: c.ID, MatchID: c.MatchID, MatchedAt: c.MatchedAt, Peer: peer,
			LastMessage: c.LastMessage, UnreadCount: c.UnreadCount, PeerLastReadAt: c.PeerLastReadAt,
		})
	}
	return out, nil
}

func (s *Service) Messages(ctx context.Context, userID, conversationID, rawCursor string, limit int) (MessagesResponse, error) {
	cursor, err := httpx.DecodeCursor(rawCursor)
	if err != nil {
		return MessagesResponse{}, ErrInvalidCursor
	}
	messages, peerReadAt, err := s.repo.ListMessages(ctx, userID, conversationID, cursor, limit)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return MessagesResponse{}, ErrConversationNotFound
		}
		return MessagesResponse{}, err
	}
	out := MessagesResponse{Messages: messages, PeerLastReadAt: peerReadAt}
	if len(messages) == limit {
		last := messages[len(messages)-1]
		out.NextCursor = httpx.EncodeCursor(last.CreatedAt, last.ID)
	}
	return out, nil
}

func (s *Service) Send(ctx context.Context, userID, conversationID, body string) (Message, error) {
	clean, err := NormalizeMessage(body)
	if err != nil {
		return Message{}, err
	}
	msg, peerID, err := s.repo.CreateMessage(ctx, userID, conversationID, clean)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return Message{}, ErrConversationNotFound
		}
		return Message{}, err
	}
	event := realtime.Event{Type: "message.created", Data: msg}
	s.publisher.Publish(peerID, event)
	s.publisher.Publish(userID, event) // other devices of the sender
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, conversationID string) (ReadResponse, error) {
	readAt, peerID, err := s.repo.MarkRead(ctx, userID, conversationID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ReadResponse{}, ErrConversationNotFound
		}
		return ReadResponse{}, err
	}
	s.publisher.Publish(peerID, realtime.Event{Type: "conversation.read", Data: map[string]any{
		"conversationId": conversationID, "userId": userID, "readAt": readAt,
	}})
	return ReadResponse{ReadAt: readAt}, nil
}

func (s *Service) Hide(ctx context.Context, userID, conversationID string) error {
	if err := s.repo.Hide(ctx, userID, conversationID); err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrConversationNotFound
		}
		return err
	}
	return nil
}

// NormalizeMessage trims the body, removes control characters (newlines and tabs are kept)
// and enforces the length limit.
func NormalizeMessage(body string) (string, error) {
	var b strings.Builder
	for _, r := range strings.TrimSpace(body) {
		if r == '\n' || r == '\t' || !unicode.IsControl(r) {
			b.WriteRune(r)
		}
	}
	clean := strings.TrimSpace(b.String())
	if clean == "" {
		return "", ErrEmptyMessage
	}
	if len([]rune(clean)) > MaxMessageRunes {
		return "", ErrMessageTooLong
	}
	return clean, nil
}
