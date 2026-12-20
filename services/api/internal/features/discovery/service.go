package discovery

import (
	"context"
	"math"
	"strings"
	"time"

	"example.com/api/internal/features/chat"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

// ConversationSummarizer builds a conversation summary for a viewer.
type ConversationSummarizer interface {
	Summary(ctx context.Context, conversationID, viewerID string, urlFor func(string) string) (chat.ConversationSummary, error)
}

type Service struct {
	repo      Repository
	chat      ConversationSummarizer
	publisher realtime.Publisher
	now       func() time.Time
}

func NewService(repo Repository, chatService ConversationSummarizer, publisher realtime.Publisher) *Service {
	return &Service{repo: repo, chat: chatService, publisher: publisher, now: time.Now}
}

// viewer loads the caller and requires a complete profile.
func (s *Service) viewer(ctx context.Context, userID string) (Viewer, error) {
	v, err := s.repo.GetViewer(ctx, userID)
	if err != nil {
		return Viewer{}, err
	}
	if v.PhotoCount == 0 {
		return Viewer{}, ErrProfileIncomplete
	}
	return v, nil
}

// BuildFeedQuery resolves preferences into concrete SQL filters.
func BuildFeedQuery(v Viewer, now time.Time, limit int) FeedQuery {
	earliest, latest := profiles.BirthdateBounds(v.Prefs.MinAge, v.Prefs.MaxAge, now)
	q := FeedQuery{
		Viewer:      v,
		ViewerAge:   profiles.AgeAt(v.Birthdate, now),
		Earliest:    earliest,
		Latest:      latest,
		MaxDistance: v.Prefs.MaxDistanceKm,
		Limit:       limit,
	}
	if v.Latitude != nil && v.Longitude != nil {
		// Bounding box pre-filter; the exact distance check happens in SQL.
		// +1 km margin covers coordinate rounding.
		d := float64(v.Prefs.MaxDistanceKm) + 1
		latDelta := d / 111.0
		minLat, maxLat := *v.Latitude-latDelta, *v.Latitude+latDelta
		q.MinLat, q.MaxLat = &minLat, &maxLat
		cos := math.Cos(*v.Latitude * math.Pi / 180)
		if cos > 0.01 {
			lonDelta := d / (111.0 * cos)
			minLon, maxLon := *v.Longitude-lonDelta, *v.Longitude+lonDelta
			// Skip the longitude box when it crosses the antimeridian.
			if minLon >= -180 && maxLon <= 180 {
				q.MinLon, q.MaxLon = &minLon, &maxLon
			}
		}
	}
	return q
}

func (s *Service) toPublic(c candidateRow, urlFor func(string) string) PublicProfile {
	photos := make([]profiles.Photo, 0, len(c.Photos))
	for _, p := range c.Photos {
		photos = append(photos, p.ToPhoto(urlFor))
	}
	interests := c.Interests
	if interests == nil {
		interests = []profiles.Interest{}
	}
	var dist *int
	if c.DistanceKm != nil {
		d := profiles.RoundDistance(*c.DistanceKm)
		dist = &d
	}
	return PublicProfile{
		UserID:           c.UserID,
		FirstName:        c.FirstName,
		Age:              profiles.AgeAt(c.Birthdate, s.now()),
		Gender:           c.Gender,
		Bio:              c.Bio,
		City:             c.City,
		JobTitle:         c.JobTitle,
		HeightCm:         c.HeightCm,
		RelationshipGoal: c.RelationshipGoal,
		Interests:        interests,
		Photos:           photos,
		DistanceKm:       dist,
		LikedYou:         c.LikedYou,
	}
}

func (s *Service) Feed(ctx context.Context, userID string, limit int, urlFor func(string) string) ([]PublicProfile, error) {
	v, err := s.viewer(ctx, userID)
	if err != nil {
		return nil, err
	}
	_ = s.repo.TouchActivity(ctx, userID)
	rows, err := s.repo.Feed(ctx, BuildFeedQuery(v, s.now(), limit))
	if err != nil {
		return nil, err
	}
	out := make([]PublicProfile, 0, len(rows))
	for _, row := range rows {
		out = append(out, s.toPublic(row, urlFor))
	}
	return out, nil
}

func (s *Service) Profile(ctx context.Context, userID, targetID string, urlFor func(string) string) (PublicProfile, error) {
	v, err := s.repo.GetViewer(ctx, userID)
	if err != nil {
		return PublicProfile{}, err
	}
	row, err := s.repo.GetProfileFor(ctx, v, targetID)
	if err != nil {
		return PublicProfile{}, err
	}
	return s.toPublic(row, urlFor), nil
}

func (s *Service) LikesReceived(ctx context.Context, userID string, limit int, cursor *httpx.Cursor, urlFor func(string) string) (LikesPage, error) {
	v, err := s.repo.GetViewer(ctx, userID)
	if err != nil {
		return LikesPage{}, err
	}
	rows, err := s.repo.LikesReceived(ctx, v, limit+1, cursor)
	if err != nil {
		return LikesPage{}, err
	}
	var next *httpx.Cursor
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[len(rows)-1]
		next = &httpx.Cursor{Time: last.SortAt, ID: last.UserID}
	}
	out := make([]PublicProfile, 0, len(rows))
	for _, row := range rows {
		out = append(out, s.toPublic(row, urlFor))
	}
	return LikesPage{Profiles: out, NextCursor: httpx.EncodeCursor(next)}, nil
}

func (s *Service) Swipe(ctx context.Context, userID string, req SwipeRequest, urlFor func(string) string) (SwipeResult, error) {
	target := strings.ToLower(strings.TrimSpace(req.TargetUserID))
	fields := map[string]string{}
	if !httpx.IsUUID(target) {
		fields["targetUserId"] = "invalid"
	}
	if req.Action != ActionLike && req.Action != ActionPass {
		fields["action"] = "must be like or pass"
	}
	if len(fields) > 0 {
		return SwipeResult{}, &httpx.ValidationError{Fields: fields}
	}
	if target == userID {
		return SwipeResult{}, ErrSelfSwipe
	}

	v, err := s.viewer(ctx, userID)
	if err != nil {
		return SwipeResult{}, err
	}
	outcome, created, err := s.repo.Swipe(ctx, userID, v.FirstName, target, req.Action)
	if err != nil {
		return SwipeResult{}, err
	}
	for _, n := range created {
		s.publisher.Publish(n.UserID, realtime.Event{Type: realtime.EventNotificationCreated, Data: n})
	}
	if outcome.ConversationID == "" {
		return SwipeResult{Matched: false}, nil
	}

	mine, err := s.chat.Summary(ctx, outcome.ConversationID, userID, urlFor)
	if err != nil {
		return SwipeResult{}, err
	}
	if theirs, err := s.chat.Summary(ctx, outcome.ConversationID, target, urlFor); err == nil {
		s.publisher.Publish(target, realtime.Event{Type: realtime.EventMatchCreated, Data: theirs})
	}
	s.publisher.Publish(userID, realtime.Event{Type: realtime.EventMatchCreated, Data: mine})
	return SwipeResult{Matched: true, Conversation: &mine}, nil
}
