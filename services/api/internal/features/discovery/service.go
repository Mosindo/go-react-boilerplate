package discovery

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/realtime"
)

var (
	ErrProfileIncomplete = apperr.Conflict("profile_incomplete", "complete your profile and add a photo first")
	ErrProfilePaused     = apperr.Conflict("profile_paused", "your profile is paused, make it visible again to discover people")
	ErrUnderReview       = apperr.Conflict("profile_under_review", "your profile is being reviewed by moderation")
	ErrTargetUnavailable = apperr.NotFound("profile_unavailable", "this profile is no longer available")
	ErrAlreadySwiped     = apperr.Conflict("already_swiped", "you already answered this profile")
	ErrSelfSwipe         = apperr.Validation("invalid_target", "you cannot swipe yourself")
	ErrNothingToUndo     = apperr.NotFound("swipe_not_undoable", "this answer can no longer be undone")
	ErrUndoMatched       = apperr.Conflict("already_matched", "you already matched with this person")
	ErrMatchNotFound     = apperr.NotFound("match_not_found", "match not found")
)

// announceTimeout bounds the notifications sent after a recorded swipe.
const announceTimeout = 10 * time.Second

// undoWindow is how long an answer can be taken back. It covers slips; after
// that, the other person may already have acted on the like.
const undoWindow = 10 * time.Minute

// Notifier creates and withdraws in-app notifications.
type Notifier interface {
	Notify(ctx context.Context, userID, kind, title, body string, data map[string]string)
	Withdraw(ctx context.Context, userID, kind string)
}

type Service struct {
	repo      Repository
	profiles  *profiles.Service
	notifier  Notifier
	publisher realtime.Publisher
	ranker    Ranker
	now       func() time.Time
}

func NewService(repo Repository, profilesService *profiles.Service, notifier Notifier, publisher realtime.Publisher, ranker Ranker) *Service {
	if ranker == nil {
		ranker = DefaultRanker{}
	}
	return &Service{repo: repo, profiles: profilesService, notifier: notifier, publisher: publisher, ranker: ranker, now: time.Now}
}

// Feed returns the next profiles to show. Already-answered profiles, blocked
// users and incompatible people are excluded server-side; `exclude` lets the
// client skip profiles it already holds in its local deck.
func (s *Service) Feed(ctx context.Context, userID string, exclude []string, limit int) ([]profiles.PublicProfile, error) {
	if err := s.requireReady(ctx, userID); err != nil {
		return nil, err
	}
	_ = s.profiles.TouchActive(ctx, userID)

	rows, err := s.repo.Candidates(ctx, userID, exclude, candidatePool)
	if err != nil {
		return nil, err
	}
	now := s.now()
	cards := make([]profiles.PublicProfile, len(rows))
	for i, row := range rows {
		cards[i] = toPublic(row, now)
	}
	if err := s.profiles.Enrich(ctx, userID, cards); err != nil {
		return nil, err
	}

	candidates := make([]Candidate, len(rows))
	for i, row := range rows {
		candidates[i] = Candidate{Profile: cards[i], LastActiveAt: row.LastActiveAt, DistanceKm: row.DistanceKm, MaxDistance: row.MaxDistance}
	}
	ranked := s.ranker.Rank(candidates, now)
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	out := make([]profiles.PublicProfile, len(ranked))
	for i, c := range ranked {
		out[i] = c.Profile
	}
	return out, nil
}

func (s *Service) Swipe(ctx context.Context, userID, targetID, action string) (SwipeResponse, error) {
	targetID = strings.ToLower(strings.TrimSpace(targetID))
	if !httpx.IsUUID(targetID) {
		return SwipeResponse{}, apperr.Validation("invalid_target", "targetUserId must be a valid id")
	}
	if targetID == userID {
		return SwipeResponse{}, ErrSelfSwipe
	}
	if action != ActionLike && action != ActionPass {
		return SwipeResponse{}, apperr.Validation("invalid_action", "action must be like or pass")
	}
	if err := s.requireReady(ctx, userID); err != nil {
		return SwipeResponse{}, err
	}

	result, err := s.repo.Swipe(ctx, userID, targetID, action)
	switch {
	case errors.Is(err, errRepoTargetInvalid):
		return SwipeResponse{}, ErrTargetUnavailable
	case errors.Is(err, errRepoAlreadySwiped):
		return SwipeResponse{}, ErrAlreadySwiped
	case err != nil:
		return SwipeResponse{}, err
	}

	// The answer is recorded for good: the other person must be told even if
	// the swiper closes the app right now, which cancels the request context.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), announceTimeout)
	defer cancel()

	// A like from someone the target already passed on never shows up in their
	// list: announcing it would send them looking for nothing.
	if action == ActionLike && !result.Matched && !result.Declined {
		s.notifier.Notify(ctx, targetID, notifications.TypeLikeReceived,
			"Quelqu'un vous a liké",
			"Découvrez qui dans l'onglet Likes : c'est gratuit.",
			map[string]string{})
		return SwipeResponse{Matched: false}, nil
	}
	if !result.Matched {
		return SwipeResponse{Matched: false}, nil
	}

	s.announceMatch(ctx, targetID, userID, result)
	mine, err := s.matchInfo(ctx, userID, targetID, result)
	if err != nil {
		return SwipeResponse{}, err
	}
	return SwipeResponse{Matched: true, Match: &mine}, nil
}

// UndoSwipe takes back a recent like or pass: the profile becomes available
// again, and a withdrawn like leaves the other person's list.
func (s *Service) UndoSwipe(ctx context.Context, userID, targetID string) error {
	action, err := s.repo.UndoSwipe(ctx, userID, targetID, undoWindow)
	switch {
	case errors.Is(err, errRepoNotFound):
		return ErrNothingToUndo
	case errors.Is(err, errRepoMatched):
		return ErrUndoMatched
	case err != nil:
		return err
	}
	if action != ActionLike {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), announceTimeout)
	defer cancel()
	// Likes share one notification: drop it only when no like is left behind it.
	remaining, err := s.repo.ReceivedLikes(ctx, targetID, nil, 1)
	if err != nil {
		log.Printf(`{"event":"like_withdraw_failed","error":%q}`, err.Error())
		return nil
	}
	if len(remaining) == 0 {
		s.notifier.Withdraw(ctx, targetID, notifications.TypeLikeReceived)
	}
	s.publisher.Publish(targetID, realtime.Event{Type: "like.removed", Data: map[string]string{}})
	return nil
}

func (s *Service) Likes(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) (LikesResponse, error) {
	rows, err := s.repo.ReceivedLikes(ctx, userID, cursor, limit+1)
	if err != nil {
		return LikesResponse{}, err
	}
	resp := LikesResponse{Profiles: []LikedProfile{}}
	if len(rows) > limit {
		last := rows[limit-1]
		next := httpx.EncodeCursor(last.LikedAt, last.UserID)
		resp.NextCursor = &next
		rows = rows[:limit]
	}
	now := s.now()
	cards := make([]profiles.PublicProfile, len(rows))
	for i, row := range rows {
		cards[i] = toPublic(row.candidateRow, now)
	}
	if err := s.profiles.Enrich(ctx, userID, cards); err != nil {
		return LikesResponse{}, err
	}
	for i, row := range rows {
		resp.Profiles = append(resp.Profiles, LikedProfile{PublicProfile: cards[i], LikedAt: row.LikedAt})
	}
	return resp, nil
}

func (s *Service) Unmatch(ctx context.Context, userID, matchID string) error {
	other, err := s.repo.Unmatch(ctx, userID, matchID)
	if errors.Is(err, errRepoNotFound) {
		return ErrMatchNotFound
	}
	if err != nil {
		return err
	}
	evt := realtime.Event{Type: "match.removed", Data: map[string]string{"matchId": matchID}}
	s.publisher.Publish(other, evt)
	s.publisher.Publish(userID, evt)
	return nil
}

// requireReady checks that the viewer can be seen by the people they answer.
// A hidden profile must not like anyone: the other person would be notified
// of a like that never shows up in their list.
func (s *Service) requireReady(ctx context.Context, userID string) error {
	status, err := s.repo.ViewerStatus(ctx, userID)
	switch {
	case err != nil:
		return err
	case !status.Complete:
		return ErrProfileIncomplete
	case status.UnderReview:
		return ErrUnderReview
	case status.Paused:
		return ErrProfilePaused
	}
	return nil
}

func (s *Service) matchInfo(ctx context.Context, viewerID, otherID string, result swipeResult) (MatchInfo, error) {
	profile, err := s.profiles.GetPublic(ctx, viewerID, otherID)
	if err != nil {
		return MatchInfo{}, err
	}
	return MatchInfo{MatchID: result.MatchID, ConversationID: result.ConversationID, Profile: profile}, nil
}

// announceMatch notifies the other person (the swiper sees the match in the
// HTTP response) and pushes realtime events to both sides.
func (s *Service) announceMatch(ctx context.Context, recipientID, otherID string, result swipeResult) {
	info, err := s.matchInfo(ctx, recipientID, otherID, result)
	if err != nil {
		log.Printf(`{"event":"match_announce_failed","error":%q}`, err.Error())
		return
	}
	s.notifier.Notify(ctx, recipientID, notifications.TypeMatchNew,
		"C'est un match !",
		"Vous et "+info.Profile.FirstName+" vous êtes likés mutuellement. Dites bonjour !",
		map[string]string{"matchId": result.MatchID, "conversationId": result.ConversationID, "userId": otherID})
	s.publisher.Publish(recipientID, realtime.Event{Type: "match.new", Data: info})

	if mine, err := s.matchInfo(ctx, otherID, recipientID, result); err == nil {
		s.publisher.Publish(otherID, realtime.Event{Type: "match.new", Data: mine})
	}
}
