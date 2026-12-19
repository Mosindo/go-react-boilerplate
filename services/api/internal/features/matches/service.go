package matches

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrMatchNotFound  = errors.New("conversation not found")
	ErrEmptyMessage   = errors.New("message cannot be empty")
	ErrMessageTooLong = errors.New("message is too long (max 2000 characters)")
)

type ProfileService interface {
	Cards(ctx context.Context, viewerID string, userIDs []string) ([]profiles.Card, error)
}

type MessageNotifier interface {
	MessageReceived(ctx context.Context, recipientID, matchID, senderName, body string)
	ConversationRead(ctx context.Context, userID, matchID string)
}

type Service struct {
	repo      Repository
	profiles  ProfileService
	notifier  MessageNotifier
	publisher realtime.Publisher
	signer    *media.Signer
}

func NewService(repo Repository, p ProfileService, n MessageNotifier, pub realtime.Publisher, signer *media.Signer) *Service {
	return &Service{repo: repo, profiles: p, notifier: n, publisher: pub, signer: signer}
}

func mapNotMember(err error) error {
	if errors.Is(err, errNotMember) {
		return ErrMatchNotFound
	}
	return err
}

func (s *Service) List(ctx context.Context, userID string, limit, offset int) ([]MatchSummary, bool, error) {
	rows, err := s.repo.List(ctx, userID, limit+1, offset)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	out := make([]MatchSummary, 0, len(rows))
	for _, r := range rows {
		summary := r.MatchSummary
		if r.PhotoID != nil {
			u := s.signer.URL(*r.PhotoID)
			summary.Peer.PhotoURL = &u
		}
		out = append(out, summary)
	}
	return out, hasMore, nil
}

func (s *Service) Get(ctx context.Context, userID, matchID string) (MatchDetail, error) {
	m, err := s.repo.Membership(ctx, userID, matchID)
	if err != nil {
		return MatchDetail{}, mapNotMember(err)
	}
	cards, err := s.profiles.Cards(ctx, userID, []string{m.PeerID})
	if err != nil {
		return MatchDetail{}, err
	}
	if len(cards) == 0 {
		return MatchDetail{}, ErrMatchNotFound
	}
	return MatchDetail{ID: matchID, CreatedAt: m.CreatedAt, Profile: cards[0]}, nil
}

func (s *Service) Messages(ctx context.Context, userID, matchID string, before *time.Time, limit int) (MessagesResponse, error) {
	m, err := s.repo.Membership(ctx, userID, matchID)
	if err != nil {
		return MessagesResponse{}, mapNotMember(err)
	}
	msgs, err := s.repo.Messages(ctx, matchID, m.ClearedAt, before, limit+1)
	if err != nil {
		return MessagesResponse{}, err
	}
	hasMore := len(msgs) > limit
	if hasMore {
		msgs = msgs[:limit]
	}
	for i := range msgs {
		msgs[i].Read = msgs[i].SenderID == userID && m.PeerLastReadAt != nil && !m.PeerLastReadAt.Before(msgs[i].CreatedAt)
	}
	return MessagesResponse{Messages: msgs, HasMore: hasMore, PeerLastReadAt: m.PeerLastReadAt}, nil
}

// NormalizeMessage trims the body and rejects empty or oversized messages.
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

func (s *Service) Send(ctx context.Context, userID, matchID, body string) (Message, error) {
	cleaned, err := NormalizeMessage(body)
	if err != nil {
		return Message{}, err
	}
	m, err := s.repo.Membership(ctx, userID, matchID)
	if err != nil {
		return Message{}, mapNotMember(err)
	}
	msg, err := s.repo.InsertMessage(ctx, matchID, userID, cleaned)
	if err != nil {
		return Message{}, mapNotMember(err)
	}

	s.publisher.Publish(ctx, []string{userID, m.PeerID}, realtime.Event{Type: "message.new", Data: msg})
	senderName, err := s.repo.FirstName(ctx, userID)
	if err != nil {
		log.Printf(`{"event":"message_sender_name_error","error":%q}`, err.Error())
	}
	s.notifier.MessageReceived(ctx, m.PeerID, matchID, senderName, cleaned)
	return msg, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, matchID string) (ReadReceipt, error) {
	m, err := s.repo.Membership(ctx, userID, matchID)
	if err != nil {
		return ReadReceipt{}, mapNotMember(err)
	}
	readAt, err := s.repo.MarkRead(ctx, userID, matchID)
	if err != nil {
		return ReadReceipt{}, mapNotMember(err)
	}
	receipt := ReadReceipt{MatchID: matchID, ReaderID: userID, ReadAt: readAt}
	s.notifier.ConversationRead(ctx, userID, matchID)
	s.publisher.Publish(ctx, []string{m.PeerID}, realtime.Event{Type: "message.read", Data: receipt})
	return receipt, nil
}

func (s *Service) Clear(ctx context.Context, userID, matchID string) error {
	if err := s.repo.Clear(ctx, userID, matchID); err != nil {
		return mapNotMember(err)
	}
	s.notifier.ConversationRead(ctx, userID, matchID)
	return nil
}

func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	peerID, err := s.repo.End(ctx, userID, matchID)
	if err != nil {
		return mapNotMember(err)
	}
	s.publisher.Publish(ctx, []string{userID, peerID}, realtime.Event{Type: "match.ended", Data: map[string]string{"matchId": matchID}})
	return nil
}
