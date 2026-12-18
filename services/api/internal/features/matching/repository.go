package matching

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProfileIncomplete = errors.New("complete your profile (with at least one photo) to discover members")
	ErrTargetUnavailable = errors.New("this profile is not available")
	ErrAlreadySwiped     = errors.New("you already answered this profile")
	ErrSelfSwipe         = errors.New("you cannot swipe yourself")
	ErrMatchNotFound     = errors.New("match not found")
)

// Recommender selects discovery candidates. The SQL implementation below can
// be replaced by a smarter engine (collaborative filtering, embeddings…)
// without changing handlers or the swipe/match logic.
type Recommender interface {
	Candidates(ctx context.Context, userID string, limit int) ([]string, error)
}

type Repository interface {
	Recommender
	ProfileComplete(ctx context.Context, userID string) (bool, error)
	Swipe(ctx context.Context, swiperID, targetID, action string) (swipeOutcome, error)
	EndMatch(ctx context.Context, userID, otherID string) error
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

func (r *PGRepository) ProfileComplete(ctx context.Context, userID string) (bool, error) {
	var ok bool
	err := r.dbPool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM profiles p
			WHERE p.user_id = $1
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
		)
	`, userID).Scan(&ok)
	return ok, err
}

// Candidates applies hard filters (mutual gender and age preferences, mutual
// distance, visibility, photos, blocks, already-answered profiles) and ranks
// the remainder with a transparent score:
//   - +3 when the candidate already liked the viewer (faster matches),
//   - +0.75 per shared interest (max 4 counted),
//   - +2 active in the last 3 days, +1 in the last 14 days,
//   - −1 per 25 km of distance, −1 when the distance is unknown,
//   - a small random jitter so the feed is not identical on every refresh.
func (r *PGRepository) Candidates(ctx context.Context, userID string, limit int) ([]string, error) {
	rows, err := r.dbPool.Query(ctx, `
		WITH me AS (
			SELECT p.user_id, p.gender, p.birthdate, p.latitude, p.longitude,
			       pr.interested_in, pr.min_age, pr.max_age, pr.max_distance_km
			FROM profiles p
			JOIN preferences pr ON pr.user_id = p.user_id
			WHERE p.user_id = $1
		),
		candidates AS (
			SELECT c.user_id,
			       cu.last_active_at,
			       CASE
			         WHEN me.latitude IS NOT NULL AND c.latitude IS NOT NULL
			           THEN distance_km(me.latitude, me.longitude, c.latitude, c.longitude)
			       END AS distance,
			       cp.max_distance_km AS their_max_distance,
			       me.max_distance_km AS my_max_distance
			FROM me
			JOIN profiles c ON c.user_id <> me.user_id
			JOIN preferences cp ON cp.user_id = c.user_id
			JOIN users cu ON cu.id = c.user_id
			WHERE c.is_visible
			  AND c.gender = ANY(me.interested_in)
			  AND me.gender = ANY(cp.interested_in)
			  AND c.birthdate <= (CURRENT_DATE - make_interval(years => me.min_age::int))
			  AND c.birthdate > (CURRENT_DATE - make_interval(years => me.max_age::int + 1))
			  AND me.birthdate <= (CURRENT_DATE - make_interval(years => cp.min_age::int))
			  AND me.birthdate > (CURRENT_DATE - make_interval(years => cp.max_age::int + 1))
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
			  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = me.user_id AND s.target_id = c.user_id)
			  AND NOT EXISTS (
			    SELECT 1 FROM blocks b
			    WHERE (b.blocker_id = me.user_id AND b.blocked_id = c.user_id)
			       OR (b.blocker_id = c.user_id AND b.blocked_id = me.user_id)
			  )
			  AND (
			    me.latitude IS NULL OR c.latitude IS NULL
			    OR c.latitude BETWEEN me.latitude - (LEAST(me.max_distance_km, cp.max_distance_km) / 111.0)
			                      AND me.latitude + (LEAST(me.max_distance_km, cp.max_distance_km) / 111.0)
			  )
		)
		SELECT c.user_id
		FROM candidates c
		WHERE c.distance IS NULL OR c.distance <= LEAST(c.my_max_distance, c.their_max_distance)
		ORDER BY (
		    CASE WHEN EXISTS (
		      SELECT 1 FROM swipes l WHERE l.swiper_id = c.user_id AND l.target_id = $1 AND l.action = 'like'
		    ) THEN 3 ELSE 0 END
		  + 0.75 * LEAST(4, (
		      SELECT COUNT(*) FROM user_interests a
		      JOIN user_interests b ON b.interest_id = a.interest_id AND b.user_id = $1
		      WHERE a.user_id = c.user_id
		    ))
		  + CASE
		      WHEN c.last_active_at > NOW() - INTERVAL '3 days' THEN 2
		      WHEN c.last_active_at > NOW() - INTERVAL '14 days' THEN 1
		      ELSE 0
		    END
		  - COALESCE(c.distance / 25.0, 1)
		  + random() * 1.5
		) DESC
		LIMIT $2
	`, userID, limit)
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
// A transaction-scoped advisory lock on the pair makes the operation atomic:
// two simultaneous likes always produce exactly one match.
func (r *PGRepository) Swipe(ctx context.Context, swiperID, targetID, action string) (swipeOutcome, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return swipeOutcome{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	a, b := orderedPair(swiperID, targetID)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, a+":"+b); err != nil {
		return swipeOutcome{}, err
	}

	var available bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM profiles p
			WHERE p.user_id = $2
			  AND p.is_visible
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
			  AND NOT EXISTS (
			    SELECT 1 FROM blocks b
			    WHERE (b.blocker_id = $1 AND b.blocked_id = $2)
			       OR (b.blocker_id = $2 AND b.blocked_id = $1)
			  )
		)
	`, swiperID, targetID).Scan(&available); err != nil {
		return swipeOutcome{}, err
	}
	if !available {
		return swipeOutcome{}, ErrTargetUnavailable
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, action)
		VALUES ($1, $2, $3)
		ON CONFLICT (swiper_id, target_id) DO NOTHING
	`, swiperID, targetID, action)
	if err != nil {
		return swipeOutcome{}, err
	}
	if tag.RowsAffected() == 0 {
		return swipeOutcome{}, ErrAlreadySwiped
	}

	out := swipeOutcome{}
	if action == ActionLike {
		var reciprocal bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_id = $1 AND target_id = $2 AND action = 'like')
		`, targetID, swiperID).Scan(&reciprocal); err != nil {
			return swipeOutcome{}, err
		}
		if reciprocal {
			var conversationID string
			if err := tx.QueryRow(ctx, `
				INSERT INTO conversations (kind, direct_key, created_by_user_id)
				VALUES ('direct', $1, $2)
				ON CONFLICT (direct_key) DO UPDATE SET updated_at = NOW()
				RETURNING id
			`, a+":"+b, swiperID).Scan(&conversationID); err != nil {
				return swipeOutcome{}, err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO conversation_participants (conversation_id, user_id)
				VALUES ($1, $2), ($1, $3)
				ON CONFLICT (conversation_id, user_id) DO NOTHING
			`, conversationID, a, b); err != nil {
				return swipeOutcome{}, err
			}
			err := tx.QueryRow(ctx, `
				INSERT INTO matches (user_a_id, user_b_id, conversation_id)
				VALUES ($1, $2, $3)
				ON CONFLICT (user_a_id, user_b_id) DO NOTHING
				RETURNING id, created_at
			`, a, b, conversationID).Scan(&out.MatchID, &out.CreatedAt)
			switch {
			case err == nil:
				out.Matched = true
			case errors.Is(err, pgx.ErrNoRows):
				// A (possibly ended) match already exists for this pair: never resurrect it.
			default:
				return swipeOutcome{}, err
			}
		}
	}

	if _, err := tx.Exec(ctx, `UPDATE users SET last_active_at = NOW() WHERE id = $1`, swiperID); err != nil {
		return swipeOutcome{}, err
	}
	return out, tx.Commit(ctx)
}

// EndMatch closes an active match and deletes its conversation for both sides.
func (r *PGRepository) EndMatch(ctx context.Context, userID, otherID string) error {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	a, b := orderedPair(userID, otherID)
	var matchID string
	err = tx.QueryRow(ctx, `
		UPDATE matches
		SET ended_at = NOW(), ended_by_user_id = $3
		WHERE user_a_id = $1 AND user_b_id = $2 AND ended_at IS NULL
		RETURNING id
	`, a, b, userID).Scan(&matchID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMatchNotFound
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM conversations WHERE direct_key = $1`, a+":"+b); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func orderedPair(x, y string) (string, string) {
	if x < y {
		return x, y
	}
	return y, x
}
