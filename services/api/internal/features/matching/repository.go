package matching

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProfileIncomplete = errors.New("complete your profile (with at least one photo) to discover people")
	ErrTargetNotFound    = errors.New("profile not found")
	ErrAlreadySwiped     = errors.New("you already responded to this profile")
	ErrSelfSwipe         = errors.New("you cannot swipe on yourself")
	ErrInvalidAction     = errors.New("action must be like or pass")
	ErrMatchNotFound     = errors.New("match not found")
)

type Repository interface {
	ViewerReady(ctx context.Context, userID string) (bool, error)
	Candidates(ctx context.Context, userID string, limit int) ([]string, error)
	Swipe(ctx context.Context, swiperID, targetID, action string) (*Match, error)
	Unmatch(ctx context.Context, userID, matchID string) (Match, error)
	TouchActivity(ctx context.Context, userID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// ViewerReady: discovery requires a profile, preferences and a photo.
func (r *PGRepository) ViewerReady(ctx context.Context, userID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			JOIN preferences pr ON pr.user_id = p.user_id
			WHERE p.user_id = $1
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
		)
	`, userID).Scan(&ok)
	return ok, err
}

// candidatesSQL implements the recommendation filter and ranking.
//
// Filters (all mutual): gender interest, age range, distance (when both
// members shared a location), visibility, at least one photo, never swiped
// by the viewer, no block in either direction.
//
// Ranking keeps the formula in one place so it can evolve independently:
// members who already liked the viewer first (their like can turn into a
// match immediately), then shared interests, then recent activity.
const candidatesSQL = `
WITH me AS (
	SELECT p.user_id, p.gender, p.birthdate, p.latitude, p.longitude,
	       pr.interested_in, pr.min_age, pr.max_age, pr.max_distance_km,
	       date_part('year', age(CURRENT_DATE, p.birthdate))::int AS age
	FROM profiles p
	JOIN preferences pr ON pr.user_id = p.user_id
	WHERE p.user_id = $1
)
SELECT c.user_id
FROM me
JOIN profiles c
  ON c.user_id <> me.user_id
 AND c.is_visible
 AND c.gender = ANY (me.interested_in)
 -- birthdate window: index friendly equivalent of "age BETWEEN min AND max"
 AND c.birthdate >  (CURRENT_DATE - make_interval(years => me.max_age + 1))
 AND c.birthdate <= (CURRENT_DATE - make_interval(years => me.min_age))
JOIN preferences cp
  ON cp.user_id = c.user_id
 AND me.gender = ANY (cp.interested_in)
 AND me.age BETWEEN cp.min_age AND cp.max_age
WHERE EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_user_id = me.user_id AND s.target_user_id = c.user_id)
  AND NOT EXISTS (
    SELECT 1 FROM blocks b
    WHERE (b.blocker_user_id = me.user_id AND b.blocked_user_id = c.user_id)
       OR (b.blocker_user_id = c.user_id AND b.blocked_user_id = me.user_id)
  )
  AND (
    me.latitude IS NULL OR c.latitude IS NULL OR (
      -- cheap bounding box first (1 degree latitude ~ 111 km), exact check after
      c.latitude BETWEEN me.latitude - (LEAST(me.max_distance_km, cp.max_distance_km) / 111.0)
                     AND me.latitude + (LEAST(me.max_distance_km, cp.max_distance_km) / 111.0)
      AND distance_km(me.latitude, me.longitude, c.latitude, c.longitude)
          <= LEAST(me.max_distance_km, cp.max_distance_km)
    )
  )
ORDER BY
  EXISTS (SELECT 1 FROM swipes l WHERE l.swiper_user_id = c.user_id AND l.target_user_id = me.user_id AND l.action = 'like') DESC,
  (SELECT COUNT(*) FROM user_interests a JOIN user_interests b ON b.interest_id = a.interest_id AND b.user_id = me.user_id WHERE a.user_id = c.user_id) DESC,
  c.last_active_at DESC,
  c.user_id
LIMIT $2`

func (r *PGRepository) Candidates(ctx context.Context, userID string, limit int) ([]string, error) {
	rows, err := r.db.Query(ctx, candidatesSQL, userID, limit)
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

// Swipe records a decision and atomically creates the match (and its
// conversation) when the like is reciprocal. A per-pair advisory lock
// serializes two members liking each other at the same instant, so exactly
// one match row is created.
func (r *PGRepository) Swipe(ctx context.Context, swiperID, targetID, action string) (*Match, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	a, b := OrderedPair(swiperID, targetID)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, a+":"+b); err != nil {
		return nil, err
	}

	var eligible bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $2 AND p.is_visible
			  AND NOT EXISTS (
			    SELECT 1 FROM blocks b
			    WHERE (b.blocker_user_id = $1 AND b.blocked_user_id = $2)
			       OR (b.blocker_user_id = $2 AND b.blocked_user_id = $1)
			  )
		)
	`, swiperID, targetID).Scan(&eligible); err != nil {
		return nil, err
	}
	if !eligible {
		return nil, ErrTargetNotFound
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO swipes (swiper_user_id, target_user_id, action)
		VALUES ($1, $2, $3)
		ON CONFLICT (swiper_user_id, target_user_id) DO NOTHING
	`, swiperID, targetID, action)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return nil, ErrTargetNotFound
		}
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrAlreadySwiped
	}

	var match *Match
	if action == ActionLike {
		var reciprocal bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_user_id = $1 AND target_user_id = $2 AND action = 'like')
		`, targetID, swiperID).Scan(&reciprocal); err != nil {
			return nil, err
		}
		if reciprocal {
			m := Match{OtherUserID: targetID}
			err := tx.QueryRow(ctx, `
				INSERT INTO matches (user_a_id, user_b_id) VALUES ($1, $2)
				ON CONFLICT (user_a_id, user_b_id) DO NOTHING
				RETURNING id, created_at
			`, a, b).Scan(&m.ID, &m.CreatedAt)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return nil, err
			}
			if err == nil {
				if err := tx.QueryRow(ctx, `
					INSERT INTO conversations (kind, match_id, created_by_user_id) VALUES ('direct', $1, $2)
					RETURNING id
				`, m.ID, swiperID).Scan(&m.ConversationID); err != nil {
					return nil, err
				}
				if _, err := tx.Exec(ctx, `
					INSERT INTO conversation_participants (conversation_id, user_id) VALUES ($1, $2), ($1, $3)
				`, m.ConversationID, swiperID, targetID); err != nil {
					return nil, err
				}
				match = &m
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return match, nil
}

func (r *PGRepository) Unmatch(ctx context.Context, userID, matchID string) (Match, error) {
	var m Match
	var a, b string
	err := r.db.QueryRow(ctx, `
		UPDATE matches m
		SET unmatched_at = NOW(), unmatched_by_user_id = $2
		WHERE m.id = $1 AND (m.user_a_id = $2 OR m.user_b_id = $2) AND m.unmatched_at IS NULL
		RETURNING m.id, m.user_a_id, m.user_b_id, m.created_at,
		          COALESCE((SELECT c.id::text FROM conversations c WHERE c.match_id = m.id), '')
	`, matchID, userID).Scan(&m.ID, &a, &b, &m.CreatedAt, &m.ConversationID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Match{}, ErrMatchNotFound
	}
	if err != nil {
		return Match{}, err
	}
	m.OtherUserID = a
	if a == userID {
		m.OtherUserID = b
	}
	return m, nil
}

// TouchActivity refreshes last_active_at at most every 5 minutes.
func (r *PGRepository) TouchActivity(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE profiles SET last_active_at = NOW()
		WHERE user_id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}

// OrderedPair returns the two ids sorted, matching the matches table layout.
func OrderedPair(x, y string) (string, string) {
	if x < y {
		return x, y
	}
	return y, x
}
