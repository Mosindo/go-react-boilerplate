package safety

import (
	"context"
	"strings"
	"unicode/utf8"

	"example.com/api/internal/features/matching"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
)

const maxDetailsRunes = 1000

type Service struct {
	repo      Repository
	signer    *storage.Signer
	publisher realtime.Publisher
}

func NewService(repo Repository, signer *storage.Signer, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, signer: signer, publisher: publisher}
}

func (s *Service) Block(ctx context.Context, blockerID, blockedID string) error {
	blockedID = strings.ToLower(blockedID)
	if blockerID == blockedID {
		return ErrSelf
	}
	ended, err := s.repo.Block(ctx, blockerID, blockedID)
	if err != nil {
		return err
	}
	s.announceEnded(ended, blockerID, blockedID)
	return nil
}

func (s *Service) Unblock(ctx context.Context, blockerID, blockedID string) error {
	return s.repo.Unblock(ctx, blockerID, strings.ToLower(blockedID))
}

func (s *Service) ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, error) {
	blocks, keys, err := s.repo.ListBlocks(ctx, blockerID)
	if err != nil {
		return nil, err
	}
	for i := range blocks {
		if keys[i] != "" {
			blocks[i].PhotoURL = s.signer.URL(keys[i])
		}
	}
	return blocks, nil
}

func (s *Service) Report(ctx context.Context, reporterID, reportedID, reason, details string) (string, error) {
	reportedID = strings.ToLower(reportedID)
	if reporterID == reportedID {
		return "", ErrSelf
	}
	details = strings.TrimSpace(details)
	if utf8.RuneCountInString(details) > maxDetailsRunes {
		details = string([]rune(details)[:maxDetailsRunes])
	}
	id, ended, err := s.repo.Report(ctx, reporterID, reportedID, reason, details)
	if err != nil {
		return "", err
	}
	s.announceEnded(ended, reporterID, reportedID)
	return id, nil
}

// announceEnded removes the conversation from both clients in real time. The
// event is the same as an unmatch so a block is not disclosed as such.
func (s *Service) announceEnded(ended *matching.Match, actorID, otherID string) {
	if ended == nil {
		return
	}
	for _, target := range []struct{ to, peer string }{{actorID, otherID}, {otherID, actorID}} {
		s.publisher.Publish(target.to, realtime.Event{
			Type: realtime.EventMatchRemoved,
			Data: map[string]string{"matchId": ended.ID, "conversationId": ended.ConversationID, "userId": target.peer},
		})
	}
}
