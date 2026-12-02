package matching

import (
	"context"
	"errors"
	"strings"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrAlreadySwiped = apperr.Conflict("already_swiped", "Vous avez déjà répondu à ce profil.")
	ErrTargetGone    = apperr.NotFound("profile_not_found", "Ce profil n'est plus disponible.")
	ErrSelfSwipe     = apperr.BadRequest("self_swipe", "Action impossible sur votre propre profil.")
	ErrMatchNotFound = apperr.NotFound("match_not_found", "Match introuvable.")
	ErrInvalidCursor = apperr.BadRequest("invalid_cursor", "Pagination invalide.")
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

func (s *Service) Swipe(ctx context.Context, userID string, req SwipeRequest) (SwipeResult, error) {
	target := strings.ToLower(strings.TrimSpace(req.TargetUserID))
	if !httpx.IsUUID(target) {
		return SwipeResult{}, apperr.BadRequest("invalid_id", "Identifiant invalide.")
	}
	if target == userID {
		return SwipeResult{}, ErrSelfSwipe
	}
	match, err := s.repo.Swipe(ctx, userID, target, req.Action)
	if err != nil {
		switch {
		case errors.Is(err, errRepoAlreadySwiped):
			return SwipeResult{}, ErrAlreadySwiped
		case errors.Is(err, errRepoTargetGone):
			return SwipeResult{}, ErrTargetGone
		case errors.Is(err, errRepoNotReady):
			return SwipeResult{}, profiles.ErrProfileRequired
		}
		return SwipeResult{}, err
	}
	if match == nil {
		return SwipeResult{Matched: false}, nil
	}

	info := &MatchInfo{MatchID: match.MatchID, ConversationID: match.ConversationID, CreatedAt: match.CreatedAt}
	for _, pair := range [][2]string{{userID, target}, {target, userID}} {
		s.publisher.Publish(pair[0], realtime.Event{Type: "match.created", Data: map[string]string{
			"matchId": info.MatchID, "conversationId": info.ConversationID, "userId": pair[1],
		}})
		if nid, ok := match.NotificationIDs[pair[0]]; ok {
			s.publisher.Publish(pair[0], realtime.Event{Type: "notification.created", Data: map[string]string{"id": nid, "type": "match"}})
		}
	}

	result := SwipeResult{Matched: true, Match: info}
	cards, err := s.cards.Cards(ctx, userID, []string{target})
	if err == nil && len(cards) == 1 {
		result.Profile = &cards[0]
	}
	return result, nil
}

func (s *Service) ReceivedLikes(ctx context.Context, userID, rawCursor string, limit int) (ReceivedLikesResponse, error) {
	cursor, err := httpx.DecodeCursor(rawCursor)
	if err != nil {
		return ReceivedLikesResponse{}, ErrInvalidCursor
	}
	likes, err := s.repo.ReceivedLikes(ctx, userID, cursor, limit)
	if err != nil {
		return ReceivedLikesResponse{}, err
	}
	ids := make([]string, len(likes))
	for i, l := range likes {
		ids[i] = l.UserID
	}
	cards, err := s.cards.Cards(ctx, userID, ids)
	if err != nil {
		return ReceivedLikesResponse{}, err
	}
	byID := make(map[string]profiles.PublicProfile, len(cards))
	for _, c := range cards {
		byID[c.UserID] = c
	}
	out := ReceivedLikesResponse{Likes: make([]ReceivedLike, 0, len(likes))}
	for _, l := range likes {
		if card, ok := byID[l.UserID]; ok {
			out.Likes = append(out.Likes, ReceivedLike{LikedAt: l.LikedAt, Profile: card})
		}
	}
	if len(likes) == limit {
		last := likes[len(likes)-1]
		out.NextCursor = httpx.EncodeCursor(last.LikedAt, last.UserID)
	}
	return out, nil
}

func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	ended, err := s.repo.EndMatch(ctx, userID, matchID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrMatchNotFound
		}
		return err
	}
	data := map[string]string{"matchId": ended.MatchID, "conversationId": ended.ConversationID}
	s.publisher.Publish(userID, realtime.Event{Type: "match.ended", Data: data})
	s.publisher.Publish(ended.PeerUserID, realtime.Event{Type: "match.ended", Data: data})
	return nil
}
