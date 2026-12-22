package chat

import (
	"context"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrConversationNotFound = apperr.NotFound("conversation_not_found", "conversation not found")
	ErrEmptyMessage         = apperr.Validation("empty_message", "message cannot be empty")
	ErrMessageTooLong       = apperr.Validation("message_too_long", "message is limited to 2000 characters")
)

type Service struct {
	repo      Repository
	signer    *media.Signer
	publisher realtime.Publisher
}

func NewService(repo Repository, signer *media.Signer, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, signer: signer, publisher: publisher}
}

func (s *Service) ListConversations(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) (ConversationsResponse, error) {
	rows, err := s.repo.ListConversations(ctx, userID, cursor, limit+1, nil)
	if err != nil {
		return ConversationsResponse{}, err
	}
	resp := ConversationsResponse{Conversations: make([]Conversation, 0, len(rows))}
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[limit-1]
		next := httpx.EncodeCursor(last.LastActivityAt, last.ID)
		resp.NextCursor = &next
	}
	for _, row := range rows {
		resp.Conversations = append(resp.Conversations, s.toConversation(row))
	}
	return resp, nil
}

func (s *Service) GetConversation(ctx context.Context, userID, conversationID string) (Conversation, error) {
	rows, err := s.repo.ListConversations(ctx, userID, nil, 1, &conversationID)
	if err != nil {
		return Conversation{}, err
	}
	if len(rows) == 0 {
		// Hidden conversations are still reachable directly while the match is active.
		if _, err := s.access(ctx, userID, conversationID); err != nil {
			return Conversation{}, err
		}
		return Conversation{}, ErrConversationNotFound
	}
	return s.toConversation(rows[0]), nil
}

func (s *Service) ListMessages(ctx context.Context, userID, conversationID string, cursor *httpx.Cursor, limit int) (MessagesResponse, error) {
	acc, err := s.access(ctx, userID, conversationID)
	if err != nil {
		return MessagesResponse{}, err
	}
	msgs, err := s.repo.ListMessages(ctx, conversationID, acc.HiddenAt, cursor, limit+1)
	if err != nil {
		return MessagesResponse{}, err
	}
	resp := MessagesResponse{Messages: msgs, PeerLastReadAt: acc.PeerLastReadAt}
	if len(msgs) > limit {
		resp.Messages = msgs[:limit]
		last := resp.Messages[limit-1]
		next := httpx.EncodeCursor(last.CreatedAt, last.ID)
		resp.NextCursor = &next
	}
	return resp, nil
}

func (s *Service) Send(ctx context.Context, userID, conversationID, body string) (Message, error) {
	cleaned, err := ValidateMessage(body)
	if err != nil {
		return Message{}, err
	}
	acc, err := s.access(ctx, userID, conversationID)
	if err != nil {
		return Message{}, err
	}
	msg, err := s.repo.CreateMessage(ctx, conversationID, userID, cleaned)
	if errors.Is(err, errRepoNotFound) {
		return Message{}, ErrConversationNotFound
	}
	if err != nil {
		return Message{}, err
	}
	evt := realtime.Event{Type: "message.new", Data: msg}
	s.publisher.Publish(acc.PeerID, evt)
	s.publisher.Publish(userID, evt) // other devices of the sender
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, conversationID string) error {
	acc, err := s.access(ctx, userID, conversationID)
	if err != nil {
		return err
	}
	readAt, err := s.repo.MarkRead(ctx, userID, conversationID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrConversationNotFound
		}
		return err
	}
	evt := realtime.Event{Type: "conversation.read", Data: ReadEvent{ConversationID: conversationID, UserID: userID, ReadAt: readAt}}
	s.publisher.Publish(acc.PeerID, evt)
	s.publisher.Publish(userID, evt)
	return nil
}

// Hide deletes the conversation for the caller only ("delete for me"): it
// leaves their list and its history stays invisible to them. If the peer
// writes again, the conversation reappears with the new messages only. The
// peer keeps the full history.
func (s *Service) Hide(ctx context.Context, userID, conversationID string) error {
	if _, err := s.access(ctx, userID, conversationID); err != nil {
		return err
	}
	if err := s.repo.Hide(ctx, userID, conversationID); err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrConversationNotFound
		}
		return err
	}
	return nil
}

func (s *Service) access(ctx context.Context, userID, conversationID string) (access, error) {
	acc, err := s.repo.Access(ctx, userID, conversationID)
	if errors.Is(err, errRepoNotFound) {
		return access{}, ErrConversationNotFound
	}
	return acc, err
}

func (s *Service) toConversation(row conversationRow) Conversation {
	c := row.Conversation
	if row.PeerPhotoID != nil {
		url := s.signer.PhotoURL(*row.PeerPhotoID)
		c.Peer.PhotoURL = &url
	}
	return c
}

// ValidateMessage trims the body, strips control characters other than
// newlines/tabs and enforces the length limit.
func ValidateMessage(body string) (string, error) {
	body = strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n"))
	body = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, body)
	body = strings.TrimSpace(body)
	if body == "" {
		return "", ErrEmptyMessage
	}
	if utf8.RuneCountInString(body) > maxMessageRunes {
		return "", ErrMessageTooLong
	}
	return body, nil
}
