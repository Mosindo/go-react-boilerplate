package chat

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

type Service struct {
	repo      Repository
	publisher realtime.Publisher
	now       func() time.Time
}

func NewService(repo Repository, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher, now: time.Now}
}

// NormalizeBody trims a message and validates its length.
func NormalizeBody(body string) (string, error) {
	body = strings.TrimSpace(strings.ToValidUTF8(body, ""))
	body = strings.Map(func(r rune) rune {
		if (r < 0x20 && r != '\n' && r != '\t') || r == 0x7f {
			return -1
		}
		return r
	}, body)
	n := utf8.RuneCountInString(body)
	if n == 0 {
		return "", httpx.NewValidationError("body", "required")
	}
	if n > MaxMessageRunes {
		return "", httpx.NewValidationError("body", "must be at most 2000 characters")
	}
	return body, nil
}

func (s *Service) toSummary(row summaryRow, urlFor func(string) string) ConversationSummary {
	user := UserSummary{UserID: row.OtherUserID, FirstName: row.OtherFirstName}
	if row.OtherBirthdate != nil {
		user.Age = profiles.AgeAt(*row.OtherBirthdate, s.now())
	}
	if row.OtherPhotoKey != nil {
		u := urlFor(*row.OtherPhotoKey)
		user.PhotoURL = &u
	}
	return ConversationSummary{
		ID:          row.ID,
		MatchID:     row.MatchID,
		MatchedAt:   row.MatchedAt,
		User:        user,
		LastMessage: row.LastMessage,
		UnreadCount: row.UnreadCount,
	}
}

func (s *Service) ListConversations(ctx context.Context, userID string, limit int, cursor *httpx.Cursor, urlFor func(string) string) (ConversationPage, error) {
	rows, err := s.repo.ListConversations(ctx, userID, limit+1, cursor)
	if err != nil {
		return ConversationPage{}, err
	}
	var next *httpx.Cursor
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[len(rows)-1]
		next = &httpx.Cursor{Time: last.SortAt, ID: last.ID}
	}
	out := make([]ConversationSummary, 0, len(rows))
	for _, row := range rows {
		out = append(out, s.toSummary(row, urlFor))
	}
	return ConversationPage{Conversations: out, NextCursor: httpx.EncodeCursor(next)}, nil
}

// Summary returns one conversation from the viewer's point of view.
func (s *Service) Summary(ctx context.Context, conversationID, viewerID string, urlFor func(string) string) (ConversationSummary, error) {
	row, err := s.repo.GetConversation(ctx, conversationID, viewerID)
	if err != nil {
		return ConversationSummary{}, err
	}
	return s.toSummary(row, urlFor), nil
}

func (s *Service) ListMessages(ctx context.Context, conversationID, userID string, limit int, cursor *httpx.Cursor) (MessagePage, error) {
	part, err := s.repo.Participation(ctx, conversationID, userID)
	if err != nil {
		return MessagePage{}, err
	}
	msgs, err := s.repo.ListMessages(ctx, conversationID, part.HiddenAt, limit+1, cursor)
	if err != nil {
		return MessagePage{}, err
	}
	var next *httpx.Cursor
	if len(msgs) > limit {
		msgs = msgs[:limit]
		last := msgs[len(msgs)-1]
		next = &httpx.Cursor{Time: last.CreatedAt, ID: last.ID}
	}
	if msgs == nil {
		msgs = []Message{}
	}
	readAt, err := s.repo.OtherLastReadAt(ctx, conversationID, userID)
	if err != nil {
		return MessagePage{}, err
	}
	return MessagePage{Messages: msgs, OtherLastReadAt: readAt, NextCursor: httpx.EncodeCursor(next)}, nil
}

func (s *Service) Send(ctx context.Context, conversationID, userID, body string) (Message, error) {
	normalized, err := NormalizeBody(body)
	if err != nil {
		return Message{}, err
	}
	part, err := s.repo.Participation(ctx, conversationID, userID)
	if err != nil {
		return Message{}, err
	}
	msg, err := s.repo.CreateMessage(ctx, conversationID, userID, normalized)
	if err != nil {
		return Message{}, err
	}
	event := realtime.Event{Type: realtime.EventMessageCreated, Data: msg}
	s.publisher.Publish(part.OtherUserID, event)
	s.publisher.Publish(userID, event)
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, conversationID, userID string) error {
	part, err := s.repo.Participation(ctx, conversationID, userID)
	if err != nil {
		return err
	}
	at, err := s.repo.MarkRead(ctx, conversationID, userID)
	if err != nil {
		return err
	}
	event := realtime.Event{Type: realtime.EventConversationRead, Data: map[string]any{
		"conversationId": conversationID, "userId": userID, "readAt": at,
	}}
	s.publisher.Publish(part.OtherUserID, event)
	s.publisher.Publish(userID, event)
	return nil
}

func (s *Service) Hide(ctx context.Context, conversationID, userID string) error {
	return s.repo.Hide(ctx, conversationID, userID)
}

func (s *Service) Unmatch(ctx context.Context, matchID, userID string) error {
	conversationID, otherID, err := s.repo.Unmatch(ctx, matchID, userID)
	if err != nil {
		return err
	}
	event := realtime.Event{Type: realtime.EventConversationRemoved, Data: map[string]string{"conversationId": conversationID}}
	s.publisher.Publish(otherID, event)
	s.publisher.Publish(userID, event)
	return nil
}
