package discovery

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/geo"
	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errRepoTargetInvalid = errors.New("discovery: target not available")
	errRepoAlreadySwiped = errors.New("discovery: already swiped")
	errRepoNotFound      = errors.New("discovery: not found")
	errRepoMatched       = errors.New("discovery: pair already matched")
)

// compatibilitySQL expresses mutual compatibility between viewer `me`
// (preferences `mp`) and candidate `c` (preferences `cp`): each one's gender
// is wanted by the other and each one's age is in the other's range.
const compatibilitySQL = `
	c.gender = ANY(mp.interested_in)
	AND me.gender = ANY(cp.interested_in)
	AND c.birthdate > (CURRENT_DATE - make_interval(years => mp.age_max + 1))::date
	AND c.birthdate <= (CURRENT_DATE - make_interval(years => mp.age_min::int))::date
	AND me.birthdate > (CURRENT_DATE - make_interval(years => cp.age_max + 1))::date
	AND me.birthdate <= (CURRENT_DATE - make_interval(years => cp.age_min::int))::date`

const notBlockedSQL = `
	NOT EXISTS (
		SELECT 1 FROM blocks b
		WHERE (b.blocker_id = me.user_id AND b.blocked_id = c.user_id)
		   OR (b.blocker_id = c.user_id AND b.blocked_id = me.user_id)
	)`

var distanceSQL = geo.HaversineSQL("me.latitude", "me.longitude", "c.latitude", "c.longitude")

// listedSQL: the candidate neither paused their profile nor is held by moderation.
const listedSQL = `c.is_visible AND c.moderation_hidden_at IS NULL`

const candidateColumns = `c.user_id, c.first_name, c.birthdate, c.gender, c.bio, c.job_title, c.relationship_goal,
	c.city, c.is_demo, c.show_distance, c.last_active_at`

type candidateRow struct {
	UserID           string
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	JobTitle         string
	RelationshipGoal string
	City             string
	IsDemo           bool
	ShowDistance     bool
	LastActiveAt     time.Time
	DistanceKm       *float64
	MaxDistance      int
}

// viewerStatus tells whether the viewer may browse and answer profiles.
type viewerStatus struct {
	Complete    bool // has a profile with at least one photo
	Paused      bool // hidden by its owner
	UnderReview bool // held by moderation
}

type likeRow struct {
	candidateRow
	LikedAt time.Time
}

type Repository interface {
	ViewerStatus(ctx context.Context, userID string) (viewerStatus, error)
	Candidates(ctx context.Context, userID string, exclude []string, limit int) ([]candidateRow, error)
	Swipe(ctx context.Context, userID, targetID, action string) (swipeResult, error)
	UndoSwipe(ctx context.Context, userID, targetID string, window time.Duration) (action string, err error)
	ReceivedLikes(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) ([]likeRow, error)
	Unmatch(ctx context.Context, userID, matchID string) (otherUserID string, err error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// ViewerStatus reports whether the user may take part in discovery. A user
// without a profile has a zero status.
func (r *PGRepository) ViewerStatus(ctx context.Context, userID string) (viewerStatus, error) {
	var s viewerStatus
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id),
		       NOT p.is_visible,
		       p.moderation_hidden_at IS NOT NULL
		FROM profiles p WHERE p.user_id = $1
	`, userID).Scan(&s.Complete, &s.Paused, &s.UnderReview)
	if errors.Is(err, pgx.ErrNoRows) {
		return viewerStatus{}, nil
	}
	return s, err
}

func (r *PGRepository) Candidates(ctx context.Context, userID string, exclude []string, limit int) ([]candidateRow, error) {
	if exclude == nil {
		exclude = []string{}
	}
	rows, err := r.db.Query(ctx, `
		SELECT `+candidateColumns+`,
		       CASE WHEN me.latitude IS NOT NULL AND c.latitude IS NOT NULL THEN `+distanceSQL+` END,
		       LEAST(mp.max_distance_km, cp.max_distance_km)
		FROM profiles me
		JOIN preferences mp ON mp.user_id = me.user_id
		JOIN profiles c ON c.user_id <> me.user_id AND `+listedSQL+`
		JOIN preferences cp ON cp.user_id = c.user_id
		WHERE me.user_id = $1
		  AND `+compatibilitySQL+`
		  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
		  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = me.user_id AND s.target_id = c.user_id)
		  AND `+notBlockedSQL+`
		  AND NOT (c.user_id = ANY($2::uuid[]))
		  AND (
		    me.latitude IS NULL OR c.latitude IS NULL OR (
		      c.latitude BETWEEN me.latitude - LEAST(mp.max_distance_km, cp.max_distance_km) / 111.0
		                     AND me.latitude + LEAST(mp.max_distance_km, cp.max_distance_km) / 111.0
		      AND `+distanceSQL+` <= LEAST(mp.max_distance_km, cp.max_distance_km)
		    )
		  )
		ORDER BY c.last_active_at DESC, c.user_id
		LIMIT $3
	`, userID, exclude, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (candidateRow, error) {
		var c candidateRow
		err := row.Scan(&c.UserID, &c.FirstName, &c.Birthdate, &c.Gender, &c.Bio, &c.JobTitle, &c.RelationshipGoal,
			&c.City, &c.IsDemo, &c.ShowDistance, &c.LastActiveAt, &c.DistanceKm, &c.MaxDistance)
		return c, err
	})
}

// Swipe records a like/pass exactly once and creates the match when the
// like is reciprocal. A transaction-scoped advisory lock on the unordered
// pair serializes concurrent swipes between the same two people, so two
// simultaneous mutual likes always produce exactly one match.
func (r *PGRepository) Swipe(ctx context.Context, userID, targetID, action string) (swipeResult, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return swipeResult{}, err
	}
	defer tx.Rollback(ctx)

	if err := db.LockUserPair(ctx, tx, userID, targetID); err != nil {
		return swipeResult{}, err
	}
	a, b := orderedPair(userID, targetID)

	// The target must be a live, complete profile that is not blocked. A like
	// additionally requires visibility and mutual compatibility.
	var available bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM profiles me
			JOIN preferences mp ON mp.user_id = me.user_id
			JOIN profiles c ON c.user_id = $2
			JOIN preferences cp ON cp.user_id = c.user_id
			WHERE me.user_id = $1
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
			  AND `+notBlockedSQL+`
			  AND ($3 = 'pass' OR (`+listedSQL+` AND `+compatibilitySQL+`))
		)
	`, userID, targetID, action).Scan(&available)
	if err != nil {
		return swipeResult{}, err
	}
	if !available {
		return swipeResult{}, errRepoTargetInvalid
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, $3)
		ON CONFLICT (swiper_id, target_id) DO NOTHING
	`, userID, targetID, action)
	if err != nil {
		return swipeResult{}, err
	}
	if tag.RowsAffected() == 0 {
		return swipeResult{}, errRepoAlreadySwiped
	}

	result := swipeResult{}
	if action == ActionLike {
		var answer string // empty when the target has not answered yet
		err := tx.QueryRow(ctx, `
			SELECT action FROM swipes WHERE swiper_id = $1 AND target_id = $2
		`, targetID, userID).Scan(&answer)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return swipeResult{}, err
		}
		result.Declined = answer == ActionPass
		if answer == ActionLike {
			err := tx.QueryRow(ctx, `
				INSERT INTO matches (user_a_id, user_b_id) VALUES ($1, $2)
				ON CONFLICT (user_a_id, user_b_id) DO NOTHING
				RETURNING id
			`, a, b).Scan(&result.MatchID)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return swipeResult{}, err
			}
			if result.MatchID != "" {
				if err := tx.QueryRow(ctx, `
					INSERT INTO conversations (match_id) VALUES ($1) RETURNING id
				`, result.MatchID).Scan(&result.ConversationID); err != nil {
					return swipeResult{}, err
				}
				if _, err := tx.Exec(ctx, `
					INSERT INTO conversation_participants (conversation_id, user_id) VALUES ($1, $2), ($1, $3)
				`, result.ConversationID, a, b); err != nil {
					return swipeResult{}, err
				}
				result.Matched = true
			}
		}
	}

	return result, tx.Commit(ctx)
}

// UndoSwipe deletes the user's answer to a profile, provided it is younger than
// window and never led to a match (even one that has ended since). It takes the
// same pair lock as Swipe, so a like cannot be withdrawn while it is matching.
func (r *PGRepository) UndoSwipe(ctx context.Context, userID, targetID string, window time.Duration) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	if err := db.LockUserPair(ctx, tx, userID, targetID); err != nil {
		return "", err
	}

	a, b := orderedPair(userID, targetID)
	var matched bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM matches WHERE user_a_id = $1 AND user_b_id = $2)
	`, a, b).Scan(&matched); err != nil {
		return "", err
	}
	if matched {
		return "", errRepoMatched
	}

	var action string
	err = tx.QueryRow(ctx, `
		DELETE FROM swipes
		WHERE swiper_id = $1 AND target_id = $2 AND created_at > NOW() - make_interval(secs => $3)
		RETURNING action
	`, userID, targetID, window.Seconds()).Scan(&action)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errRepoNotFound
	}
	if err != nil {
		return "", err
	}
	return action, tx.Commit(ctx)
}

// ReceivedLikes lists people who liked the user and are still waiting for an
// answer. This is free for everyone: no feature of the app is paywalled.
func (r *PGRepository) ReceivedLikes(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) ([]likeRow, error) {
	var cursorAt *time.Time
	var cursorID *string
	if cursor != nil {
		cursorAt, cursorID = &cursor.At, &cursor.ID
	}
	rows, err := r.db.Query(ctx, `
		SELECT `+candidateColumns+`,
		       CASE WHEN me.latitude IS NOT NULL AND c.latitude IS NOT NULL THEN `+distanceSQL+` END,
		       mp.max_distance_km,
		       s.created_at
		FROM swipes s
		JOIN profiles me ON me.user_id = s.target_id
		JOIN preferences mp ON mp.user_id = me.user_id
		JOIN profiles c ON c.user_id = s.swiper_id AND `+listedSQL+`
		JOIN preferences cp ON cp.user_id = c.user_id
		WHERE s.target_id = $1
		  AND s.action = 'like'
		  AND NOT EXISTS (SELECT 1 FROM swipes back WHERE back.swiper_id = $1 AND back.target_id = s.swiper_id)
		  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
		  AND `+notBlockedSQL+`
		  AND `+compatibilitySQL+`
		  AND ($2::timestamptz IS NULL OR (s.created_at, s.swiper_id) < ($2, $3::uuid))
		ORDER BY s.created_at DESC, s.swiper_id DESC
		LIMIT $4
	`, userID, cursorAt, cursorID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (likeRow, error) {
		var l likeRow
		err := row.Scan(&l.UserID, &l.FirstName, &l.Birthdate, &l.Gender, &l.Bio, &l.JobTitle, &l.RelationshipGoal,
			&l.City, &l.IsDemo, &l.ShowDistance, &l.LastActiveAt, &l.DistanceKm, &l.MaxDistance, &l.LikedAt)
		return l, err
	})
}

// Unmatch ends an active match the user belongs to. Swipes are kept, so
// the two people never reappear to each other in discovery.
func (r *PGRepository) Unmatch(ctx context.Context, userID, matchID string) (string, error) {
	var other string
	err := r.db.QueryRow(ctx, `
		UPDATE matches SET unmatched_at = NOW(), unmatched_by = $2
		WHERE id = $1 AND (user_a_id = $2 OR user_b_id = $2) AND unmatched_at IS NULL
		RETURNING CASE WHEN user_a_id = $2 THEN user_b_id ELSE user_a_id END
	`, matchID, userID).Scan(&other)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errRepoNotFound
	}
	return other, err
}

func orderedPair(x, y string) (string, string) {
	if x < y {
		return x, y
	}
	return y, x
}

func toPublic(c candidateRow, now time.Time) profiles.PublicProfile {
	p := profiles.PublicProfile{
		UserID:           c.UserID,
		FirstName:        c.FirstName,
		Age:              profiles.Age(c.Birthdate, now),
		Gender:           c.Gender,
		Bio:              c.Bio,
		JobTitle:         c.JobTitle,
		RelationshipGoal: c.RelationshipGoal,
		City:             c.City,
		IsDemo:           c.IsDemo,
	}
	if c.DistanceKm != nil && c.ShowDistance {
		d := geo.ApproximateDistanceKm(*c.DistanceKm)
		p.DistanceKm = &d
	}
	return p
}
