package matching

import (
	"context"
	"log"
	"time"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

const candidatePoolSize = 200

// CardRenderer is the subset of the profiles service used to render cards.
type CardRenderer interface {
	Cards(ctx context.Context, viewerID string, userIDs []string) ([]profiles.Card, error)
}

// Notifier is the subset of the notifications service used here.
type Notifier interface {
	Notify(ctx context.Context, userID, kind, title, body string, data map[string]string) (notifications.Notification, error)
}

type Service struct {
	repo      Repository
	cards     CardRenderer
	notifier  Notifier
	publisher realtime.Publisher
	ranker    Ranker
	now       func() time.Time
}

func NewService(repo Repository, cards CardRenderer, notifier Notifier, publisher realtime.Publisher) *Service {
	return &Service{
		repo:      repo,
		cards:     cards,
		notifier:  notifier,
		publisher: publisher,
		ranker:    DefaultRanker(),
		now:       time.Now,
	}
}

// WithRanker swaps the recommendation strategy.
func (s *Service) WithRanker(r Ranker) *Service {
	s.ranker = r
	return s
}

// Discover returns the next ranked batch of profiles. Profiles disappear from
// discovery as soon as they are liked or passed, so no cursor is needed.
func (s *Service) Discover(ctx context.Context, userID string, limit int) (DiscoverResponse, error) {
	readiness, maxDistance, err := s.repo.Readiness(ctx, userID)
	if err != nil {
		return DiscoverResponse{}, err
	}
	out := DiscoverResponse{
		Profiles: []profiles.Card{},
		Readiness: ReadinessView{
			Ready:          readiness.Ready(),
			HasProfile:     readiness.HasProfile,
			HasPreferences: readiness.HasPreferences,
			HasPhoto:       readiness.HasPhoto,
			HasLocation:    readiness.HasLocation,
		},
	}
	if !readiness.Ready() {
		return out, nil
	}

	pool, err := s.repo.CandidatePool(ctx, userID, candidatePoolSize)
	if err != nil {
		return DiscoverResponse{}, err
	}
	ranked := s.ranker.Rank(s.now(), maxDistance, pool)
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	ids := make([]string, len(ranked))
	for i, c := range ranked {
		ids[i] = c.UserID
	}
	cards, err := s.cards.Cards(ctx, userID, ids)
	if err != nil {
		return DiscoverResponse{}, err
	}
	out.Profiles = cards
	return out, nil
}

func (s *Service) Decide(ctx context.Context, userID, targetID, action string) (DecideResponse, error) {
	result, err := s.repo.Decide(ctx, userID, targetID, action)
	if err != nil {
		return DecideResponse{}, err
	}
	resp := DecideResponse{Action: result.Action, AlreadyDecided: result.AlreadyDecided, Matched: result.Match != nil}

	if result.Match != nil {
		views, err := s.matchViews(ctx, userID, []MatchRow{*result.Match})
		if err != nil {
			return DecideResponse{}, err
		}
		if len(views) == 1 {
			resp.Match = &views[0]
		}
	}
	if result.AlreadyDecided {
		return resp, nil
	}

	switch {
	case result.Match != nil:
		s.announceMatch(ctx, userID, targetID, *result.Match)
	case result.Action == ActionLike:
		if _, err := s.notifier.Notify(ctx, targetID, notifications.TypeLikeReply,
			"Quelqu'un vous a remarqué", "Une personne a aimé votre profil. Découvrez qui dans l'onglet J'aime.",
			map[string]string{}); err != nil {
			log.Printf(`{"event":"notify_like_failed","error":%q}`, err.Error())
		}
	}
	return resp, nil
}

// announceMatch notifies both people and pushes a realtime event to each with
// the match as seen from their side.
func (s *Service) announceMatch(ctx context.Context, userID, peerID string, match MatchRow) {
	cards, err := s.cards.Cards(ctx, userID, []string{userID, peerID})
	if err != nil {
		log.Printf(`{"event":"announce_match_cards_failed","error":%q}`, err.Error())
		return
	}
	byID := map[string]profiles.Card{}
	for _, c := range cards {
		byID[c.UserID] = c
	}
	for _, side := range []struct{ me, peer string }{{userID, peerID}, {peerID, userID}} {
		peer := byID[side.peer]
		view := MatchView{
			ID:             match.ID,
			ConversationID: match.ConversationID,
			CreatedAt:      match.CreatedAt,
			Peer:           toPeer(peer),
		}
		if _, err := s.notifier.Notify(ctx, side.me, notifications.TypeMatch,
			"C'est réciproque !", "Vous et "+peer.FirstName+" vous plaisez mutuellement. Dites bonjour !",
			map[string]string{"matchId": match.ID, "conversationId": match.ConversationID, "userId": side.peer}); err != nil {
			log.Printf(`{"event":"notify_match_failed","error":%q}`, err.Error())
		}
		s.publisher.Publish(side.me, realtime.Event{Type: realtime.EventMatchCreated, Data: view})
	}
}

func (s *Service) LikesReceived(ctx context.Context, userID string, limit, offset int) ([]profiles.Card, error) {
	ids, err := s.repo.LikesReceived(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return s.cards.Cards(ctx, userID, ids)
}

func (s *Service) Matches(ctx context.Context, userID string, limit, offset int) ([]MatchView, error) {
	rows, err := s.repo.ListMatches(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return s.matchViews(ctx, userID, rows)
}

func (s *Service) Match(ctx context.Context, userID, matchID string) (MatchView, error) {
	row, err := s.repo.GetMatchByID(ctx, userID, matchID)
	if err != nil {
		return MatchView{}, err
	}
	views, err := s.matchViews(ctx, userID, []MatchRow{row})
	if err != nil {
		return MatchView{}, err
	}
	if len(views) == 0 {
		return MatchView{}, ErrMatchNotFound
	}
	return views[0], nil
}

func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	m, err := s.repo.DeleteMatch(ctx, userID, matchID)
	if err != nil {
		return err
	}
	payload := map[string]string{"matchId": m.ID, "conversationId": m.ConversationID}
	s.publisher.Publish(userID, realtime.Event{Type: realtime.EventMatchEnded, Data: payload})
	s.publisher.Publish(m.PeerID, realtime.Event{Type: realtime.EventMatchEnded, Data: payload})
	return nil
}

// ViewProfile returns a full card if the viewer is allowed to see it.
func (s *Service) ViewProfile(ctx context.Context, viewerID, targetID string) (ProfileResponse, error) {
	rel, err := s.repo.Relationship(ctx, viewerID, targetID)
	if err != nil {
		return ProfileResponse{}, err
	}
	if !rel.TargetVisible {
		return ProfileResponse{}, ErrTargetUnavailable
	}
	cards, err := s.cards.Cards(ctx, viewerID, []string{targetID})
	if err != nil {
		return ProfileResponse{}, err
	}
	if len(cards) == 0 {
		return ProfileResponse{}, ErrTargetUnavailable
	}
	return ProfileResponse{Profile: cards[0], MatchID: rel.MatchID, LikedMe: rel.LikedMe, MyLike: rel.MyDecision}, nil
}

func (s *Service) matchViews(ctx context.Context, userID string, rows []MatchRow) ([]MatchView, error) {
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.PeerID
	}
	cards, err := s.cards.Cards(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]profiles.Card, len(cards))
	for _, c := range cards {
		byID[c.UserID] = c
	}
	views := make([]MatchView, 0, len(rows))
	for _, r := range rows {
		card, ok := byID[r.PeerID]
		if !ok {
			continue
		}
		views = append(views, MatchView{
			ID:             r.ID,
			ConversationID: r.ConversationID,
			CreatedAt:      r.CreatedAt,
			Peer:           toPeer(card),
			LastMessage:    r.LastMessage,
			UnreadCount:    r.UnreadCount,
			PeerLastReadAt: r.PeerLastReadAt,
		})
	}
	return views, nil
}

func toPeer(card profiles.Card) PeerView {
	peer := PeerView{UserID: card.UserID, FirstName: card.FirstName, Age: card.Age}
	if len(card.Photos) > 0 {
		main := card.Photos[0]
		peer.Photo = &main
	}
	return peer
}
