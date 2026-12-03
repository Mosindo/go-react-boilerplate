package discovery

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProfileIncomplete = errors.New("complete your profile first")
	ErrTargetNotFound    = errors.New("profile not found")
	ErrAlreadySwiped     = errors.New("profile already processed")
	ErrSelfSwipe         = errors.New("cannot swipe yourself")
)

// CandidateSource returns ranked candidate ids for a viewer. The PostgreSQL
// implementation below is ranking v1; a smarter recommender can be plugged in
// behind this interface without changing the HTTP layer.
type CandidateSource interface {
	Candidates(ctx context.Context, viewerID string, exclude []string, limit int) ([]string, error)
}

type Repository interface {
	CandidateSource
	ViewerState(ctx context.Context, userID string) (viewerState, error)
	Swipe(ctx context.Context, swiperID, targetID, direction string) (swipeOutcome, error)
	ReceivedLikes(ctx context.Context, userID string, before *time.Time, limit int) ([]likeRow, error)
}

type PGRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) *PGRepository {
	return &PGRepository{pool: pool}
}

func (r *PGRepository) ViewerState(ctx context.Context, userID string) (viewerState, error) {
	var s viewerState
	var firstName *string
	err := r.pool.QueryRow(ctx, `
		SELECT p.first_name,
		       EXISTS (SELECT 1 FROM preferences WHERE user_id = $1),
		       (SELECT COUNT(*) FROM photos WHERE user_id = $1)
		FROM users u LEFT JOIN profiles p ON p.user_id = u.id
		WHERE u.id = $1
	`, userID).Scan(&firstName, &s.HasPreferences, &s.PhotoCount)
	if err != nil {
		return viewerState{}, err
	}
	if firstName != nil {
		s.HasProfile = true
		s.FirstName = *firstName
	}
	return s, nil
}

// Candidates applies every hard filter in SQL (mutual gender and age
// preferences, distance, blocks in both directions, already processed
// profiles, profiles without photo or paused) and ranks the rest.
//
// Ranking v1 score:
//
//	+3    the candidate already liked the viewer (likely match)
//	+0..2 recent activity (2 if active in the last 24h, 1 if last 7 days)
//	+0.5  per shared interest
//	-0..1 relative distance within the viewer's radius
func (r *PGRepository) Candidates(ctx context.Context, viewerID string, exclude []string, limit int) ([]string, error) {
	if exclude == nil {
		exclude = []string{}
	}
	rows, err := r.pool.Query(ctx, `
		WITH me AS (
			SELECT p.user_id, p.gender, p.latitude, p.longitude,
			       date_part('year', age(p.birthdate))::int AS age,
			       pr.interested_in, pr.min_age, pr.max_age, pr.max_distance_km
			FROM profiles p
			JOIN preferences pr ON pr.user_id = p.user_id
			WHERE p.user_id = $1
		)
		SELECT c.user_id
		FROM me
		JOIN profiles c ON c.user_id <> me.user_id
		JOIN preferences cp ON cp.user_id = c.user_id
		CROSS JOIN LATERAL (
			SELECT distance_km(me.latitude, me.longitude, c.latitude, c.longitude) AS km
		) d
		WHERE c.is_discoverable
		  AND c.gender = ANY (me.interested_in)
		  AND me.gender = ANY (cp.interested_in)
		  AND c.birthdate <= (CURRENT_DATE - make_interval(years => me.min_age))::date
		  AND c.birthdate > (CURRENT_DATE - make_interval(years => me.max_age + 1))::date
		  AND me.age BETWEEN cp.min_age AND cp.max_age
		  AND (
			me.latitude IS NULL
			OR (
				c.latitude BETWEEN me.latitude - me.max_distance_km / 111.0 AND me.latitude + me.max_distance_km / 111.0
				AND d.km <= me.max_distance_km
				AND d.km <= cp.max_distance_km
			)
		  )
		  AND c.user_id <> ALL ($2::uuid[])
		  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
		  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = me.user_id AND s.target_id = c.user_id)
		  AND NOT EXISTS (
			SELECT 1 FROM blocks b
			WHERE (b.blocker_id = me.user_id AND b.blocked_id = c.user_id)
			   OR (b.blocker_id = c.user_id AND b.blocked_id = me.user_id)
		  )
		ORDER BY (
			CASE WHEN EXISTS (
				SELECT 1 FROM swipes l WHERE l.swiper_id = c.user_id AND l.target_id = me.user_id AND l.direction = 'like'
			) THEN 3 ELSE 0 END
			+ CASE WHEN c.last_active_at > NOW() - INTERVAL '1 day' THEN 2
			       WHEN c.last_active_at > NOW() - INTERVAL '7 days' THEN 1 ELSE 0 END
			+ 0.5 * (
				SELECT COUNT(*) FROM user_interests a
				JOIN user_interests b ON b.interest_id = a.interest_id AND b.user_id = c.user_id
				WHERE a.user_id = me.user_id
			)
			- COALESCE(d.km / me.max_distance_km, 0)
		) DESC, c.last_active_at DESC, c.user_id
		LIMIT $3
	`, viewerID, exclude, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]string, 0, limit)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// Swipe records a decision and creates the match when interest is mutual.
// A per-pair advisory lock serialises two simultaneous likes so that the
// match is created exactly once and never missed.
func (r *PGRepository) Swipe(ctx context.Context, swiperID, targetID, direction string) (swipeOutcome, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return swipeOutcome{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtextextended(
			LEAST($1::uuid, $2::uuid)::text || ':' || GREATEST($1::uuid, $2::uuid)::text, 0))
	`, swiperID, targetID); err != nil {
		return swipeOutcome{}, err
	}

	var available bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $2
			  AND (
				p.is_discoverable
				OR EXISTS (SELECT 1 FROM swipes l WHERE l.swiper_id = $2 AND l.target_id = $1 AND l.direction = 'like')
			  )
		   )
		   AND NOT EXISTS (
			SELECT 1 FROM blocks
			WHERE (blocker_id = $1 AND blocked_id = $2) OR (blocker_id = $2 AND blocked_id = $1)
		   )
	`, swiperID, targetID).Scan(&available); err != nil {
		return swipeOutcome{}, err
	}
	if !available {
		return swipeOutcome{}, ErrTargetNotFound
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, direction) VALUES ($1, $2, $3)
		ON CONFLICT (swiper_id, target_id) DO NOTHING
	`, swiperID, targetID, direction)
	if err != nil {
		return swipeOutcome{}, err
	}
	if tag.RowsAffected() == 0 {
		return swipeOutcome{}, ErrAlreadySwiped
	}

	var out swipeOutcome
	err = tx.QueryRow(ctx, `SELECT direction FROM swipes WHERE swiper_id = $2 AND target_id = $1`, swiperID, targetID).
		Scan(&out.ReverseDirection)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return swipeOutcome{}, err
	}

	if direction == DirectionLike && out.ReverseDirection == DirectionLike {
		err = tx.QueryRow(ctx, `
			INSERT INTO matches (user_a_id, user_b_id)
			VALUES (LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid))
			ON CONFLICT (user_a_id, user_b_id) DO NOTHING
			RETURNING id, created_at
		`, swiperID, targetID).Scan(&out.MatchID, &out.MatchCreatedAt)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return swipeOutcome{}, err
		}
	}

	return out, tx.Commit(ctx)
}

// ReceivedLikes lists members who liked userID and are still waiting for a
// decision. Members are free to see who liked them: nothing is paywalled.
func (r *PGRepository) ReceivedLikes(ctx context.Context, userID string, before *time.Time, limit int) ([]likeRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT s.swiper_id, s.created_at
		FROM swipes s
		JOIN profiles p ON p.user_id = s.swiper_id AND p.is_discoverable
		WHERE s.target_id = $1
		  AND s.direction = 'like'
		  AND ($2::timestamptz IS NULL OR s.created_at < $2)
		  AND NOT EXISTS (SELECT 1 FROM swipes mine WHERE mine.swiper_id = $1 AND mine.target_id = s.swiper_id)
		  AND NOT EXISTS (
			SELECT 1 FROM blocks b
			WHERE (b.blocker_id = $1 AND b.blocked_id = s.swiper_id) OR (b.blocker_id = s.swiper_id AND b.blocked_id = $1)
		  )
		ORDER BY s.created_at DESC
		LIMIT $3
	`, userID, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]likeRow, 0, limit)
	for rows.Next() {
		var l likeRow
		if err := rows.Scan(&l.UserID, &l.LikedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
