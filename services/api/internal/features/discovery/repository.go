package discovery

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errAlreadySwiped = errors.New("already swiped")

type Repository interface {
	TouchActivity(ctx context.Context, userID string) error
	Candidates(ctx context.Context, viewerID string, includeDemo bool, limit int) ([]string, error)
	// Swipe records the decision and, for a reciprocal like, creates the
	// match and its conversation atomically.
	Swipe(ctx context.Context, swiperID, targetID, direction string, includeDemo bool) (*createdMatch, error)
	FirstNames(ctx context.Context, a, b string) ([2]string, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) TouchActivity(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET last_active_at = NOW()
		WHERE id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}

// eligibilitySQL lists the hard rules: both users' preferences must match
// each other (gender, age, distance), the candidate profile must be complete
// and discoverable, and nobody already processed or blocked can come back.
const eligibilitySQL = `
	WITH me AS (
		SELECT p.user_id, p.gender, p.latitude, p.longitude,
		       date_part('year', age(p.birthdate))::int AS age,
		       pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km, u.is_demo
		FROM profiles p
		JOIN preferences pr ON pr.user_id = p.user_id
		JOIN users u ON u.id = p.user_id
		WHERE p.user_id = $1
	)
	SELECT c.user_id
	FROM me
	JOIN profiles c ON c.user_id <> me.user_id
	JOIN preferences cp ON cp.user_id = c.user_id
	JOIN users cu ON cu.id = c.user_id
	WHERE c.discoverable
	  AND c.first_name <> '' AND c.birthdate IS NOT NULL AND c.gender IS NOT NULL
	  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
	  AND c.gender = ANY (me.interested_in)
	  AND me.gender = ANY (cp.interested_in)
	  AND c.birthdate <= (CURRENT_DATE - make_interval(years => me.age_min))::date
	  AND c.birthdate > (CURRENT_DATE - make_interval(years => me.age_max + 1))::date
	  AND me.age BETWEEN cp.age_min AND cp.age_max
	  AND ($2 OR me.is_demo OR NOT cu.is_demo)
	  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = me.user_id AND s.target_id = c.user_id)
	  AND NOT EXISTS (
		SELECT 1 FROM blocks b
		WHERE (b.blocker_id = me.user_id AND b.blocked_id = c.user_id)
		   OR (b.blocker_id = c.user_id AND b.blocked_id = me.user_id)
	  )
	  AND NOT EXISTS (
		SELECT 1 FROM matches m
		WHERE m.user_a_id = LEAST(me.user_id, c.user_id) AND m.user_b_id = GREATEST(me.user_id, c.user_id)
	  )
	  AND (
		me.latitude IS NULL
		OR (
			c.latitude IS NOT NULL
			AND c.latitude BETWEEN me.latitude - me.max_distance_km / 111.0 AND me.latitude + me.max_distance_km / 111.0
			AND distance_km(me.latitude, me.longitude, c.latitude, c.longitude) <= LEAST(me.max_distance_km, cp.max_distance_km)
		)
	  )
`

func (r *PGRepository) Candidates(ctx context.Context, viewerID string, includeDemo bool, limit int) ([]string, error) {
	rows, err := r.db.Query(ctx, eligibilitySQL+`
		ORDER BY (`+rankingScoreSQL+`) DESC, cu.last_active_at DESC, c.user_id
		LIMIT $3
	`, viewerID, includeDemo, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (r *PGRepository) Swipe(ctx context.Context, swiperID, targetID, direction string, includeDemo bool) (*createdMatch, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Serialise the two users of a pair so simultaneous mutual likes always
	// produce exactly one match.
	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtextextended(LEAST($1::text, $2::text) || ':' || GREATEST($1::text, $2::text), 0))
	`, swiperID, targetID); err != nil {
		return nil, err
	}

	var already bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_id = $1 AND target_id = $2)`, swiperID, targetID).Scan(&already); err != nil {
		return nil, err
	}
	if already {
		return nil, errAlreadySwiped
	}

	// The target must satisfy exactly the same rules as the discovery feed
	// (mutual preferences, distance, blocks), so a client cannot like
	// someone it would never have been shown.
	var available bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM (`+eligibilitySQL+`) e WHERE e.user_id = $3)`,
		swiperID, includeDemo, targetID).Scan(&available); err != nil {
		return nil, err
	}
	if !available {
		return nil, ErrTargetUnavailable
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, direction) VALUES ($1, $2, $3)
		ON CONFLICT (swiper_id, target_id) DO NOTHING
	`, swiperID, targetID, direction)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, errAlreadySwiped
	}

	var match *createdMatch
	if direction == DirectionLike {
		var reciprocal bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_id = $2 AND target_id = $1 AND direction = 'like')
		`, swiperID, targetID).Scan(&reciprocal); err != nil {
			return nil, err
		}
		if reciprocal {
			m := createdMatch{}
			err := tx.QueryRow(ctx, `
				INSERT INTO matches (user_a_id, user_b_id)
				VALUES (LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid))
				ON CONFLICT (user_a_id, user_b_id) DO NOTHING
				RETURNING id, created_at
			`, swiperID, targetID).Scan(&m.ID, &m.CreatedAt)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return nil, err
			}
			if err == nil {
				if _, err := tx.Exec(ctx, `INSERT INTO conversations (id) VALUES ($1)`, m.ID); err != nil {
					return nil, err
				}
				if _, err := tx.Exec(ctx, `
					INSERT INTO conversation_participants (conversation_id, user_id) VALUES ($1, $2), ($1, $3)
				`, m.ID, swiperID, targetID); err != nil {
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

func (r *PGRepository) FirstNames(ctx context.Context, a, b string) ([2]string, error) {
	var names [2]string
	err := r.db.QueryRow(ctx, `
		SELECT (SELECT first_name FROM profiles WHERE user_id = $1), (SELECT first_name FROM profiles WHERE user_id = $2)
	`, a, b).Scan(&names[0], &names[1])
	return names, err
}
