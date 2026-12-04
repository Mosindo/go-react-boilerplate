package matching

import (
	"context"
	"errors"

	"example.com/api/internal/features/profiles"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProfileIncomplete = errors.New("profile incomplete")
	ErrNotAvailable      = errors.New("profile not available")
	ErrAlreadySwiped     = errors.New("already swiped")
	ErrMatchNotFound     = errors.New("match not found")
)

type Repository interface {
	ViewerReady(ctx context.Context, userID string) (bool, error)
	Candidates(ctx context.Context, viewerID string, poolSize int) ([]Candidate, error)
	Swipe(ctx context.Context, swiperID, targetID, action string) (*Match, error)
	Unmatch(ctx context.Context, userID, matchID string) (Match, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

// candidateSQL selects profiles eligible for viewer $1. Every rule is mutual:
// each side's gender and age must match the other's preferences, and the
// distance must be within both maximum distances. Already swiped profiles,
// blocks in either direction, hidden/paused or moderated accounts and
// incomplete profiles are excluded. The latitude bounding box lets Postgres
// use idx_profiles_latitude before computing exact distances.
const candidateSQL = `
	SELECT p.user_id,
	       ` + profiles.DistanceSQL + ` AS distance_km,
	       vp.max_distance_km,
	       u.last_active_at,
	       EXISTS (
	         SELECT 1 FROM swipes l WHERE l.swiper_id = p.user_id AND l.target_id = v.user_id AND l.action = 'like'
	       ) AS liked_viewer,
	       (
	         SELECT COUNT(*) FROM user_interests a
	         JOIN user_interests b ON b.interest_id = a.interest_id AND b.user_id = p.user_id
	         WHERE a.user_id = v.user_id
	       ) AS shared_interests
	FROM profiles v
	JOIN preferences vp ON vp.user_id = v.user_id
	JOIN profiles p ON p.user_id <> v.user_id
	JOIN preferences pp ON pp.user_id = p.user_id
	JOIN users u ON u.id = p.user_id AND u.status = 'active'
	WHERE v.user_id = $1
	  AND v.latitude IS NOT NULL
	  AND p.discoverable
	  AND p.latitude IS NOT NULL
	  AND p.latitude BETWEEN v.latitude - vp.max_distance_km / 111.0 AND v.latitude + vp.max_distance_km / 111.0
	  AND p.gender = ANY (vp.interested_in)
	  AND v.gender = ANY (pp.interested_in)
	  AND p.birthdate >  (CURRENT_DATE - make_interval(years => vp.age_max + 1))
	  AND p.birthdate <= (CURRENT_DATE - make_interval(years => vp.age_min))
	  AND v.birthdate >  (CURRENT_DATE - make_interval(years => pp.age_max + 1))
	  AND v.birthdate <= (CURRENT_DATE - make_interval(years => pp.age_min))
	  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
	  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = v.user_id AND s.target_id = p.user_id)
	  AND NOT EXISTS (
	    SELECT 1 FROM blocks b
	    WHERE (b.blocker_id = v.user_id AND b.blocked_id = p.user_id)
	       OR (b.blocker_id = p.user_id AND b.blocked_id = v.user_id)
	  )
	  AND ` + profiles.DistanceSQL + ` <= LEAST(vp.max_distance_km, pp.max_distance_km)
`

func (r *PGRepository) ViewerReady(ctx context.Context, userID string) (bool, error) {
	var ready bool
	err := r.dbPool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $1 AND p.latitude IS NOT NULL
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
		)
	`, userID).Scan(&ready)
	return ready, err
}

func (r *PGRepository) Candidates(ctx context.Context, viewerID string, poolSize int) ([]Candidate, error) {
	rows, err := r.dbPool.Query(ctx, candidateSQL+`
		ORDER BY u.last_active_at DESC, p.user_id
		LIMIT $2
	`, viewerID, poolSize)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Candidate, error) {
		var c Candidate
		err := row.Scan(&c.UserID, &c.DistanceKm, &c.MaxDistanceKm, &c.LastActiveAt, &c.LikedViewer, &c.SharedInterests)
		return c, err
	})
}

// Swipe records a like/pass and creates the match when the like is mutual.
// A transaction-scoped advisory lock on the (unordered) pair makes two
// simultaneous reciprocal likes produce exactly one match.
func (r *PGRepository) Swipe(ctx context.Context, swiperID, targetID, action string) (*Match, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	low, high := orderedPair(swiperID, targetID)
	if err := LockPair(ctx, tx, swiperID, targetID); err != nil {
		return nil, err
	}

	var alreadySwiped bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_id = $1 AND target_id = $2)
	`, swiperID, targetID).Scan(&alreadySwiped); err != nil {
		return nil, err
	}
	if alreadySwiped {
		return nil, ErrAlreadySwiped
	}

	// Never trust the client: the target must be a valid candidate right now.
	var eligible bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (`+candidateSQL+` AND p.user_id = $2)`, swiperID, targetID).Scan(&eligible); err != nil {
		return nil, err
	}
	if !eligible {
		return nil, ErrNotAvailable
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, $3)
	`, swiperID, targetID, action); err != nil {
		return nil, err
	}

	if action != ActionLike {
		return nil, tx.Commit(ctx)
	}

	var reciprocal bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_id = $2 AND target_id = $1 AND action = 'like')
	`, swiperID, targetID).Scan(&reciprocal); err != nil {
		return nil, err
	}
	if !reciprocal {
		return nil, tx.Commit(ctx)
	}

	match := Match{UserLowID: low, UserHighID: high}
	err = tx.QueryRow(ctx, `
		INSERT INTO matches (user_low_id, user_high_id) VALUES ($1, $2)
		ON CONFLICT (user_low_id, user_high_id) DO NOTHING
		RETURNING id, created_at
	`, low, high).Scan(&match.ID, &match.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		// A previous match between these users was ended: do not resurrect it.
		return nil, tx.Commit(ctx)
	}
	if err != nil {
		return nil, err
	}

	if err := tx.QueryRow(ctx, `
		INSERT INTO conversations (match_id) VALUES ($1) RETURNING id
	`, match.ID).Scan(&match.ConversationID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO conversation_participants (conversation_id, user_id) VALUES ($1, $2), ($1, $3)
	`, match.ConversationID, low, high); err != nil {
		return nil, err
	}
	return &match, tx.Commit(ctx)
}

func (r *PGRepository) Unmatch(ctx context.Context, userID, matchID string) (Match, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return Match{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var m Match
	err = tx.QueryRow(ctx, `
		SELECT id, user_low_id, user_high_id, created_at FROM matches
		WHERE id = $1 AND (user_low_id = $2 OR user_high_id = $2) AND unmatched_at IS NULL
		FOR UPDATE
	`, matchID, userID).Scan(&m.ID, &m.UserLowID, &m.UserHighID, &m.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Match{}, ErrMatchNotFound
	}
	if err != nil {
		return Match{}, err
	}
	ended, err := EndMatchTx(ctx, tx, m.UserLowID, m.UserHighID, userID)
	if err != nil {
		return Match{}, err
	}
	if ended == nil {
		return Match{}, ErrMatchNotFound
	}
	return *ended, tx.Commit(ctx)
}

// EndMatchTx closes an active match (unmatch or block) inside the given
// transaction (shared with the safety feature) and deletes its conversation: once unmatched, neither side can
// read or send messages anymore. Returns nil when there was no active match.
func EndMatchTx(ctx context.Context, tx pgx.Tx, userA, userB, by string) (*Match, error) {
	low, high := orderedPair(userA, userB)
	m := Match{UserLowID: low, UserHighID: high}
	err := tx.QueryRow(ctx, `
		UPDATE matches SET unmatched_at = NOW(), unmatched_by = $3
		WHERE user_low_id = $1 AND user_high_id = $2 AND unmatched_at IS NULL
		RETURNING id, created_at
	`, low, high, by).Scan(&m.ID, &m.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := tx.QueryRow(ctx, `
		DELETE FROM conversations WHERE match_id = $1 RETURNING id
	`, m.ID).Scan(&m.ConversationID); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	return &m, nil
}

// LockPair takes a transaction-scoped advisory lock on an unordered user pair.
// Swipes and blocks on the same pair are therefore serialised.
func LockPair(ctx context.Context, tx pgx.Tx, a, b string) error {
	low, high := orderedPair(a, b)
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, low+":"+high)
	return err
}

func orderedPair(a, b string) (string, string) {
	if a < b {
		return a, b
	}
	return b, a
}
