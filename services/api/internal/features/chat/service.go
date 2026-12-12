package chat

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/features/photos"
	"example.com/api/internal/platform/realtime"
)

var ErrInvalidMessage = errors.New("messages must contain 1 to 2000 characters")

type Service struct {
	repo      Repository
	photos    *photos.Service
	publisher realtime.Publisher
	now       func() time.Time
}

func NewService(repo Repository, photoService *photos.Service, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, photos: photoService, publisher: publisher, now: time.Now}
}

func (s *Service) ListMatches(ctx context.Context, userID string, limit, offset int) ([]MatchSummary, error) {
	rows, err := s.repo.ListMatches(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return s.summaries(ctx, rows)
}

// GetMatch returns the summary of a match from userID's point of view.
func (s *Service) GetMatch(ctx context.Context, userID, matchID string) (MatchSummary, error) {
	row, err := s.repo.GetMatch(ctx, userID, matchID)
	if err != nil {
		return MatchSummary{}, err
	}
	list, err := s.summaries(ctx, []matchRow{row})
	if err != nil {
		return MatchSummary{}, err
	}
	return list[0], nil
}

func (s *Service) ListMessages(ctx context.Context, userID, matchID, beforeID string, limit int) (MessagesResponse, error) {
	list, hasMore, err := s.repo.ListMessages(ctx, userID, matchID, beforeID, limit)
	if err != nil {
		return MessagesResponse{}, err
	}
	return MessagesResponse{Messages: list, HasMore: hasMore}, nil
}

// NormalizeMessage trims a message body and strips control characters.
func NormalizeMessage(raw string) (string, error) {
	body := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.TrimSpace(raw))
	if body == "" || utf8.RuneCountInString(body) > MaxMessageLen {
		return "", ErrInvalidMessage
	}
	return body, nil
}

func (s *Service) SendMessage(ctx context.Context, userID, matchID, raw string) (Message, error) {
	body, err := NormalizeMessage(raw)
	if err != nil {
		return Message{}, err
	}
	senderName, err := s.repo.FirstName(ctx, userID)
	if err != nil {
		return Message{}, err
	}
	created, err := s.repo.CreateMessage(ctx, userID, matchID, body, senderName)
	if err != nil {
		return Message{}, err
	}
	s.publisher.Publish(ctx, []string{created.RecipientID, userID}, EventMessageCreated, created.Message)
	if created.Notification != nil {
		s.publisher.Publish(ctx, []string{created.RecipientID}, EventNotification, created.Notification)
	}
	return created.Message, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, matchID string) error {
	otherID, readAt, err := s.repo.MarkRead(ctx, userID, matchID)
	if err != nil {
		return err
	}
	s.publisher.Publish(ctx, []string{otherID, userID}, EventMessagesRead, ReadEvent{MatchID: matchID, ReaderUserID: userID, ReadAt: readAt})
	return nil
}

func (s *Service) Hide(ctx context.Context, userID, matchID string) error {
	return s.repo.Hide(ctx, userID, matchID)
}

func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	otherID, err := s.repo.Unmatch(ctx, userID, matchID)
	if err != nil {
		return err
	}
	s.publisher.Publish(ctx, []string{otherID, userID}, EventMatchRemoved, map[string]string{"matchId": matchID})
	return nil
}

func (s *Service) summaries(ctx context.Context, rows []matchRow) ([]MatchSummary, error) {
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.OtherID)
	}
	photoMap, err := s.photos.PhotosByUsers(ctx, ids)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := make([]MatchSummary, 0, len(rows))
	for _, r := range rows {
		user := MatchUser{UserID: r.OtherID, FirstName: r.FirstName, Age: ageOn(r.Birthdate, now), IsDemo: r.IsDemo}
		if list := photoMap[r.OtherID]; len(list) > 0 {
			main := list[0]
			user.Photo = &main
		}
		out = append(out, MatchSummary{ID: r.ID, CreatedAt: r.CreatedAt, User: user, LastMessage: r.LastMessage, UnreadCount: r.UnreadCount})
	}
	return out, nil
}

func ageOn(birthdate, now time.Time) int {
	years := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		years--
	}
	return years
}
