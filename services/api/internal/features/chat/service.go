package chat

import (
	"context"
	"strings"
	"unicode/utf8"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
)

const (
	defaultConversationsLimit = 30
	maxConversationsLimit     = 50
	defaultMessagesLimit      = 40
	maxMessagesLimit          = 100
	maxMessageRunes           = 2000
)

type Service struct {
	repo      Repository
	signer    *storage.Signer
	publisher realtime.Publisher
}

func NewService(repo Repository, signer *storage.Signer, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, signer: signer, publisher: publisher}
}

// NormalizeMessage trims the body and enforces 1..2000 characters.
func NormalizeMessage(body string) (string, error) {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return "", ErrEmptyMessage
	}
	if utf8.RuneCountInString(trimmed) > maxMessageRunes {
		return "", ErrMessageTooLong
	}
	return trimmed, nil
}

func (s *Service) ListConversations(ctx context.Context, userID string, limit int, cursor *httpx.Cursor) (ConversationsResponse, error) {
	if limit <= 0 || limit > maxConversationsLimit {
		limit = defaultConversationsLimit
	}
	items, keys, err := s.repo.ListConversations(ctx, userID, limit+1, cursor)
	if err != nil {
		return ConversationsResponse{}, err
	}
	resp := ConversationsResponse{Conversations: []Conversation{}}
	for i, c := range items {
		if i == limit {
			next := httpx.EncodeCursor(items[i-1].SortAt, items[i-1].ID)
			resp.NextCursor = &next
			break
		}
		c.Peer.PhotoURL = s.photoURL(keys[i])
		resp.Conversations = append(resp.Conversations, c)
	}
	return resp, nil
}

func (s *Service) GetConversation(ctx context.Context, userID, conversationID string) (Conversation, error) {
	c, key, err := s.repo.GetConversation(ctx, userID, conversationID)
	if err != nil {
		return Conversation{}, err
	}
	c.Peer.PhotoURL = s.photoURL(key)
	return c, nil
}

func (s *Service) ListMessages(ctx context.Context, userID, conversationID string, limit int, before *httpx.Cursor) (MessagesResponse, error) {
	if limit <= 0 || limit > maxMessagesLimit {
		limit = defaultMessagesLimit
	}
	messages, peerReadAt, err := s.repo.ListMessages(ctx, userID, conversationID, limit+1, before)
	if err != nil {
		return MessagesResponse{}, err
	}
	resp := MessagesResponse{Messages: messages, PeerLastReadAt: peerReadAt}
	if len(messages) > limit {
		resp.Messages = messages[:limit]
		last := resp.Messages[limit-1]
		next := httpx.EncodeCursor(last.CreatedAt, last.ID)
		resp.NextCursor = &next
	}
	if resp.Messages == nil {
		resp.Messages = []Message{}
	}
	return resp, nil
}

// SendMessage stores the message and pushes it in real time to both
// participants (the sender may have several devices connected).
func (s *Service) SendMessage(ctx context.Context, userID, conversationID, body string) (Message, error) {
	normalized, err := NormalizeMessage(body)
	if err != nil {
		return Message{}, err
	}
	message, peerID, err := s.repo.CreateMessage(ctx, userID, conversationID, normalized)
	if err != nil {
		return Message{}, err
	}
	event := realtime.Event{Type: realtime.EventMessageCreated, Data: message}
	s.publisher.Publish(peerID, event)
	s.publisher.Publish(userID, event)
	return message, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, conversationID string) (ReadReceipt, error) {
	receipt, peerID, err := s.repo.MarkRead(ctx, userID, conversationID)
	if err != nil {
		return ReadReceipt{}, err
	}
	event := realtime.Event{Type: realtime.EventConversationRead, Data: receipt}
	s.publisher.Publish(peerID, event)
	s.publisher.Publish(userID, event)
	return receipt, nil
}

func (s *Service) Clear(ctx context.Context, userID, conversationID string) error {
	return s.repo.Clear(ctx, userID, conversationID)
}

func (s *Service) photoURL(key string) string {
	if key == "" {
		return ""
	}
	return s.signer.URL(key)
}
