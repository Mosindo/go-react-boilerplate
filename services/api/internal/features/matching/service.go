package matching

import (
	"context"
	"errors"
	"log"
	"time"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
)

var (
	ErrProfileIncomplete  = errors.New("complete your profile to discover people")
	ErrProfileUnavailable = errors.New("profile unavailable")
	ErrSelfSwipe          = errors.New("cannot swipe yourself")
)

const (
	defaultDiscoveryLimit = 10
	maxDiscoveryLimit     = 30
	candidatePoolSize     = 150
	defaultMatchesLimit   = 30
	maxMatchesLimit       = 50
)

type URLSigner interface {
	URL(key string) string
}

// Notifier creates persistent notifications for a new match.
type Notifier interface {
	NotifyMatch(ctx context.Context, userID, otherUserID, otherFirstName, conversationID string) error
}

// Publisher pushes realtime events.
type Publisher interface {
	Publish(userID string, eventType string, data any)
}

type Service struct {
	repo      Repository
	ranker    Ranker
	signer    URLSigner
	notifier  Notifier
	publisher Publisher
	now       func() time.Time
}

func NewService(repo Repository, ranker Ranker, signer URLSigner, notifier Notifier, publisher Publisher) *Service {
	if ranker == nil {
		ranker = HeuristicRanker{}
	}
	return &Service{repo: repo, ranker: ranker, signer: signer, notifier: notifier, publisher: publisher, now: time.Now}
}

// birthdateBounds converts an age range into a birthdate range:
// age in [minAge, maxAge]  <=>  bornAfter < birthdate <= bornNotAfter.
func birthdateBounds(minAge, maxAge int, now time.Time) (bornAfter, bornNotAfter time.Time) {
	return yearsBefore(now, maxAge+1), yearsBefore(now, minAge)
}

// yearsBefore subtracts whole years; Feb 29 maps to Feb 28 in non-leap years
// (time.AddDate would roll over to Mar 1 and shift the age boundary).
func yearsBefore(now time.Time, years int) time.Time {
	y := now.Year() - years
	d := now.Day()
	if now.Month() == time.February && d == 29 && !(y%4 == 0 && (y%100 != 0 || y%400 == 0)) {
		d = 28
	}
	return time.Date(y, now.Month(), d, 0, 0, 0, 0, time.UTC)
}

func (s *Service) buildQuery(v Viewer, limit int, target string, excludeSwiped bool) CandidateQuery {
	now := s.now()
	after, notAfter := birthdateBounds(v.AgeMin, v.AgeMax, now)
	dLat, dLng := profiles.BoundingBox(v.Latitude, float64(v.MaxDistanceKm))
	if v.Longitude-dLng < -180 || v.Longitude+dLng > 180 {
		dLng = 180 // the box crosses the antimeridian: skip the longitude prefilter
	}
	return CandidateQuery{
		Viewer:        v,
		ViewerAge:     profiles.Age(v.Birthdate, now),
		BornAfter:     after,
		BornNotAfter:  notAfter,
		DeltaLat:      dLat,
		DeltaLng:      dLng,
		Limit:         limit,
		TargetUserID:  target,
		ExcludeSwiped: excludeSwiped,
	}
}

func (s *Service) viewer(ctx context.Context, userID string) (Viewer, error) {
	v, err := s.repo.GetViewer(ctx, userID)
	if err != nil {
		return Viewer{}, err
	}
	if !v.IsComplete {
		return Viewer{}, ErrProfileIncomplete
	}
	return v, nil
}

// Discover returns the next ranked profiles the user has not swiped yet.
func (s *Service) Discover(ctx context.Context, userID string, limit int) ([]ProfileCard, error) {
	if limit <= 0 || limit > maxDiscoveryLimit {
		limit = defaultDiscoveryLimit
	}
	v, err := s.viewer(ctx, userID)
	if err != nil {
		return nil, err
	}
	_ = s.repo.TouchLastActive(ctx, userID)

	pool, err := s.repo.FindCandidates(ctx, s.buildQuery(v, candidatePoolSize, "", true))
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(pool))
	for i, c := range pool {
		ids[i] = c.UserID
	}
	shared, err := s.repo.SharedInterestCounts(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	for i := range pool {
		pool[i].SharedInterests = shared[pool[i].UserID]
	}

	ranked := s.ranker.Rank(v, pool, s.now())
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	return s.cards(ctx, v, ranked)
}

// cards assembles public cards, preserving the ranked order.
func (s *Service) cards(ctx context.Context, v Viewer, ranked []Candidate) ([]ProfileCard, error) {
	if len(ranked) == 0 {
		return []ProfileCard{}, nil
	}
	ids := make([]string, len(ranked))
	for i, c := range ranked {
		ids[i] = c.UserID
	}
	rows, photos, interests, viewerInterests, err := s.repo.LoadCards(ctx, v.UserID, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*ProfileCard, len(rows))
	now := s.now()
	for _, row := range rows {
		card := &ProfileCard{
			UserID:    row.UserID,
			FirstName: row.FirstName,
			Age:       profiles.Age(row.Birthdate, now),
			Gender:    row.Gender,
			Bio:       row.Bio,
			JobTitle:  row.JobTitle,
			City:      row.City,
			Photos:    []CardPhoto{},
			Interests: []CardInterest{},
			IsDemo:    row.IsDemo,
		}
		if row.ShowDistance {
			d := profiles.DisplayDistanceKm(profiles.DistanceKm(v.Latitude, v.Longitude, row.Latitude, row.Longitude))
			card.DistanceKm = &d
		}
		byID[row.UserID] = card
	}
	for _, p := range photos {
		if card, ok := byID[p.UserID]; ok {
			card.Photos = append(card.Photos, CardPhoto{ID: p.ID, URL: s.signer.URL(p.Key), Width: p.Width, Height: p.Height})
		}
	}
	for _, i := range interests {
		if card, ok := byID[i.UserID]; ok {
			card.Interests = append(card.Interests, CardInterest{ID: i.ID, Label: i.Label, Shared: viewerInterests[i.ID]})
		}
	}
	out := make([]ProfileCard, 0, len(ranked))
	for _, c := range ranked {
		if card, ok := byID[c.UserID]; ok {
			out = append(out, *card)
		}
	}
	return out, nil
}

// GetProfile returns a public profile if the viewer may see it: either the
// two users are matched, or the profile is currently eligible for the
// viewer's discovery. Blocked users are never visible.
func (s *Service) GetProfile(ctx context.Context, viewerID, targetID string) (ProfileCard, error) {
	if viewerID == targetID {
		return ProfileCard{}, ErrProfileUnavailable
	}
	blocked, err := s.repo.IsBlockedEitherWay(ctx, viewerID, targetID)
	if err != nil {
		return ProfileCard{}, err
	}
	if blocked {
		return ProfileCard{}, ErrProfileUnavailable
	}
	v, err := s.repo.GetViewer(ctx, viewerID)
	if err != nil {
		return ProfileCard{}, err
	}
	matched, err := s.repo.AreMatched(ctx, viewerID, targetID)
	if err != nil {
		return ProfileCard{}, err
	}
	if !matched {
		if !v.IsComplete {
			return ProfileCard{}, ErrProfileIncomplete
		}
		found, err := s.repo.FindCandidates(ctx, s.buildQuery(v, 1, targetID, false))
		if err != nil {
			return ProfileCard{}, err
		}
		if len(found) == 0 {
			return ProfileCard{}, ErrProfileUnavailable
		}
	}
	cards, err := s.cards(ctx, v, []Candidate{{UserID: targetID}})
	if err != nil {
		return ProfileCard{}, err
	}
	if len(cards) == 0 {
		return ProfileCard{}, ErrProfileUnavailable
	}
	return cards[0], nil
}

// Swipe records a like or pass. The target must be eligible for the
// swiper's discovery — the client cannot like arbitrary user ids.
func (s *Service) Swipe(ctx context.Context, swiperID, targetID, action string) (SwipeResponse, error) {
	if swiperID == targetID {
		return SwipeResponse{}, ErrSelfSwipe
	}
	v, err := s.viewer(ctx, swiperID)
	if err != nil {
		return SwipeResponse{}, err
	}
	found, err := s.repo.FindCandidates(ctx, s.buildQuery(v, 1, targetID, false))
	if err != nil {
		return SwipeResponse{}, err
	}
	if len(found) == 0 {
		return SwipeResponse{}, ErrProfileUnavailable
	}

	created, err := s.repo.RecordSwipe(ctx, swiperID, targetID, action)
	if err != nil {
		if isForeignKeyViolation(err) || errors.Is(err, ErrBlocked) {
			return SwipeResponse{}, ErrProfileUnavailable
		}
		return SwipeResponse{}, err
	}
	if created == nil {
		return SwipeResponse{Matched: false}, nil
	}

	mine, err := s.summary(ctx, swiperID, created.MatchID)
	if err != nil {
		return SwipeResponse{}, err
	}
	theirs, err := s.summary(ctx, targetID, created.MatchID)
	if err != nil {
		return SwipeResponse{}, err
	}
	s.announceMatch(ctx, swiperID, mine)
	s.announceMatch(ctx, targetID, theirs)
	return SwipeResponse{Matched: true, Match: &mine}, nil
}

func (s *Service) announceMatch(ctx context.Context, userID string, m MatchSummary) {
	if s.notifier != nil {
		if err := s.notifier.NotifyMatch(ctx, userID, m.User.ID, m.User.FirstName, m.ConversationID); err != nil {
			log.Printf(`{"event":"notify_match_error","error":%q}`, err.Error())
		}
	}
	if s.publisher != nil {
		s.publisher.Publish(userID, "match.created", m)
	}
}

func (s *Service) summary(ctx context.Context, userID, matchID string) (MatchSummary, error) {
	row, err := s.repo.GetMatchSummary(ctx, userID, matchID)
	if err != nil {
		return MatchSummary{}, err
	}
	return s.toSummary(row), nil
}

func (s *Service) toSummary(row matchRow) MatchSummary {
	m := row.MatchSummary
	if !row.OtherBirthdate.IsZero() {
		m.User.Age = profiles.Age(row.OtherBirthdate, s.now())
	}
	if row.PhotoKey != nil {
		m.User.PhotoURL = s.signer.URL(*row.PhotoKey)
	}
	return m
}

// ListMatches pages through the user's matches/conversations.
func (s *Service) ListMatches(ctx context.Context, userID, rawCursor string, limit int) (MatchesResponse, error) {
	cursor, err := httpx.DecodeCursor(rawCursor)
	if err != nil {
		return MatchesResponse{}, err
	}
	if limit <= 0 || limit > maxMatchesLimit {
		limit = defaultMatchesLimit
	}
	rows, err := s.repo.ListMatches(ctx, userID, cursor, limit+1)
	if err != nil {
		return MatchesResponse{}, err
	}
	resp := MatchesResponse{Matches: make([]MatchSummary, 0, len(rows))}
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[len(rows)-1]
		next := httpx.EncodeCursor(last.SortAt, last.MatchID)
		resp.NextCursor = &next
	}
	for _, row := range rows {
		resp.Matches = append(resp.Matches, s.toSummary(row))
	}
	return resp, nil
}

// Unmatch deletes the match and its conversation for both users.
func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	other, err := s.repo.DeleteMatch(ctx, userID, matchID)
	if err != nil {
		return err
	}
	if s.publisher != nil {
		payload := map[string]string{"matchId": matchID}
		s.publisher.Publish(userID, "match.removed", payload)
		s.publisher.Publish(other, "match.removed", payload)
	}
	return nil
}
