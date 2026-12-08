package chat

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	apperrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var (
	// Not-a-member and does-not-exist share one answer so match ids cannot be probed.
	ErrMatchNotFound  = apperrors.NotFound("match_not_found", "conversation not found")
	ErrEmptyMessage   = apperrors.BadRequest("empty_message", "message cannot be empty")
	ErrMessageTooLong = apperrors.BadRequest("message_too_long", "message must be at most 2000 characters")
	ErrInvalidCursor  = apperrors.BadRequest("invalid_cursor", "invalid cursor")
)

type ProfileReader interface {
	Summaries(ctx context.Context, userIDs []string) (map[string]profiles.Summary, error)
}

type Notifier interface {
	Notify(ctx context.Context, in notifications.Input)
	MarkRefRead(ctx context.Context, userID, kind, refID string)
}

type Service struct {
	repo     Repository
	profiles ProfileReader
	notifier Notifier
	pub      realtime.Publisher
}

func NewService(repo Repository, profiles ProfileReader, notifier Notifier, pub realtime.Publisher) *Service {
	return &Service{repo: repo, profiles: profiles, notifier: notifier, pub: pub}
}

func (s *Service) ListMatches(ctx context.Context, userID, cursor string, limit int) (MatchesResponse, error) {
	before, beforeID, err := decodeMatchCursor(cursor)
	if err != nil {
		return MatchesResponse{}, err
	}
	rows, err := s.repo.ListMatches(ctx, userID, before, beforeID, limit)
	if err != nil {
		return MatchesResponse{}, err
	}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.OtherUserID)
	}
	summaries, err := s.profiles.Summaries(ctx, ids)
	if err != nil {
		return MatchesResponse{}, err
	}
	resp := MatchesResponse{Matches: make([]MatchSummary, 0, len(rows))}
	for _, r := range rows {
		user, ok := summaries[r.OtherUserID]
		if !ok {
			user = profiles.Summary{UserID: r.OtherUserID}
		}
		resp.Matches = append(resp.Matches, MatchSummary{
			ID: r.ID, CreatedAt: r.CreatedAt, User: user, LastMessage: r.LastMessage, UnreadCount: r.UnreadCount,
		})
	}
	if len(rows) == limit {
		last := rows[len(rows)-1]
		next := encodeMatchCursor(last.ActivityAt, last.ID)
		resp.NextCursor = &next
	}
	return resp, nil
}

func (s *Service) GetMatch(ctx context.Context, userID, matchID string) (MatchSummary, error) {
	m, err := s.membership(ctx, matchID, userID)
	if err != nil {
		return MatchSummary{}, err
	}
	summaries, err := s.profiles.Summaries(ctx, []string{m.OtherUserID})
	if err != nil {
		return MatchSummary{}, err
	}
	return MatchSummary{ID: m.MatchID, CreatedAt: m.CreatedAt, User: summaries[m.OtherUserID]}, nil
}

func (s *Service) ListMessages(ctx context.Context, userID, matchID, beforeID string, limit int) (MessagesResponse, error) {
	if beforeID != "" && !httpx.IsUUID(beforeID) {
		return MessagesResponse{}, ErrInvalidCursor
	}
	m, err := s.membership(ctx, matchID, userID)
	if err != nil {
		return MessagesResponse{}, err
	}
	msgs, err := s.repo.ListMessages(ctx, matchID, beforeID, limit)
	if err != nil {
		return MessagesResponse{}, err
	}
	resp := MessagesResponse{Messages: msgs, OtherLastReadAt: m.OtherLastReadAt}
	if len(msgs) == limit {
		next := msgs[len(msgs)-1].ID
		resp.NextCursor = &next
	}
	return resp, nil
}

func (s *Service) Send(ctx context.Context, userID, matchID, body string) (Message, error) {
	normalized, err := NormalizeMessage(body)
	if err != nil {
		return Message{}, err
	}
	m, err := s.membership(ctx, matchID, userID)
	if err != nil {
		return Message{}, err
	}
	msg, err := s.repo.InsertMessage(ctx, matchID, userID, normalized)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return Message{}, ErrMatchNotFound
		}
		return Message{}, err
	}

	event := realtime.Event{Type: EventMessageNew, Data: msg}
	s.pub.Publish(m.OtherUserID, event)
	s.pub.Publish(userID, event) // other devices of the sender

	senderName := "Someone"
	if summaries, err := s.profiles.Summaries(ctx, []string{userID}); err == nil && summaries[userID].FirstName != "" {
		senderName = summaries[userID].FirstName
	}
	s.notifier.Notify(ctx, notifications.Input{
		UserID: m.OtherUserID,
		Type:   notifications.TypeMessage,
		RefID:  matchID,
		Title:  "New message from " + senderName,
		Body:   preview(normalized),
		Data:   map[string]string{"matchId": matchID, "userId": userID},
	})
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, matchID string) (time.Time, error) {
	m, err := s.membership(ctx, matchID, userID)
	if err != nil {
		return time.Time{}, err
	}
	readAt, err := s.repo.MarkRead(ctx, matchID, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return time.Time{}, ErrMatchNotFound
		}
		return time.Time{}, err
	}
	s.pub.Publish(m.OtherUserID, realtime.Event{Type: EventMessageRead, Data: ReadEvent{MatchID: matchID, UserID: userID, ReadAt: readAt}})
	s.notifier.MarkRefRead(ctx, userID, notifications.TypeMessage, matchID)
	return readAt, nil
}

// Unmatch ends the conversation for both users. Messages stay unreachable and
// are removed with the accounts.
func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	other, err := s.repo.EndMatch(ctx, matchID, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrMatchNotFound
		}
		return err
	}
	ev := realtime.Event{Type: EventMatchEnded, Data: MatchEndedEvent{MatchID: matchID}}
	s.pub.Publish(other, ev)
	s.pub.Publish(userID, ev)
	return nil
}

func (s *Service) membership(ctx context.Context, matchID, userID string) (membership, error) {
	m, err := s.repo.Membership(ctx, matchID, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return membership{}, ErrMatchNotFound
		}
		return membership{}, err
	}
	return m, nil
}

// NormalizeMessage trims a message, strips control characters (except new
// lines and tabs) and enforces the length limit.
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

func preview(body string) string {
	flat := strings.Join(strings.Fields(body), " ")
	if utf8.RuneCountInString(flat) <= 80 {
		return flat
	}
	return string([]rune(flat)[:79]) + "…"
}

func encodeMatchCursor(at time.Time, id string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(at.UTC().Format(time.RFC3339Nano) + "|" + id))
}

func decodeMatchCursor(cursor string) (*time.Time, string, error) {
	if cursor == "" {
		return nil, "", nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, "", ErrInvalidCursor
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 || !httpx.IsUUID(parts[1]) {
		return nil, "", ErrInvalidCursor
	}
	t, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return nil, "", ErrInvalidCursor
	}
	return &t, parts[1], nil
}
