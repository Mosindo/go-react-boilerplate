package matching

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errRepoAlreadySwiped = errors.New("already swiped")
	errRepoNotFound      = errors.New("not found")
	errRepoBlocked       = errors.New("blocked")
)

// OrderedPair returns the canonical (smaller, larger) ordering used by the matches table.
func OrderedPair(a, b string) (string, string) {
	if a < b {
		return a, b
	}
	return b, a
}

type Repository interface {
	TargetSwipeable(ctx context.Context, swiperID, targetID string) (bool, error)
	RecordSwipe(ctx context.Context, swiperID, targetID, action string) (*Match, error)
	GetMatchForUser(ctx context.Context, matchID, userID string) (Match, error)
	DeleteMatch(ctx context.Context, matchID string) error
}

type PGRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) *PGRepository {
	return &PGRepository{pool: pool}
}

// TargetSwipeable: the target has a profile, is not the swiper, and no block exists either way.
func (r *PGRepository) TargetSwipeable(ctx context.Context, swiperID, targetID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $2 AND $1 <> $2
			  AND NOT EXISTS (
				SELECT 1 FROM blocks b
				WHERE (b.blocker_id = $1 AND b.blocked_id = $2) OR (b.blocker_id = $2 AND b.blocked_id = $1)
			  )
		)
	`, swiperID, targetID).Scan(&ok)
	return ok, err
}

// RecordSwipe stores the decision and, for a like answered by a reciprocal like, creates the match
// in the same transaction. A per-pair advisory lock makes simultaneous mutual likes produce exactly
// one match; the primary key on swipes rejects repeated decisions.
func (r *PGRepository) RecordSwipe(ctx context.Context, swiperID, targetID, action string) (*Match, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	a, b := OrderedPair(swiperID, targetID)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('pair:' || $1::uuid::text || ':' || $2::uuid::text, 0))`, a, b); err != nil {
		return nil, err
	}

	var blocked bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM blocks
			WHERE (blocker_id = $1 AND blocked_id = $2) OR (blocker_id = $2 AND blocked_id = $1)
		)
	`, swiperID, targetID).Scan(&blocked); err != nil {
		return nil, err
	}
	if blocked {
		return nil, errRepoBlocked
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, $3)
	`, swiperID, targetID, action); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, errRepoAlreadySwiped
		}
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

	var m Match
	err = tx.QueryRow(ctx, `
		INSERT INTO matches (user_a_id, user_b_id) VALUES ($1, $2)
		ON CONFLICT (user_a_id, user_b_id) DO NOTHING
		RETURNING id, user_a_id, user_b_id, created_at
	`, a, b).Scan(&m.ID, &m.UserAID, &m.UserBID, &m.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, tx.Commit(ctx)
	}
	if err != nil {
		return nil, err
	}
	return &m, tx.Commit(ctx)
}

func (r *PGRepository) GetMatchForUser(ctx context.Context, matchID, userID string) (Match, error) {
	var m Match
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_a_id, user_b_id, created_at
		FROM matches
		WHERE id = $1 AND (user_a_id = $2 OR user_b_id = $2)
	`, matchID, userID).Scan(&m.ID, &m.UserAID, &m.UserBID, &m.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Match{}, errRepoNotFound
	}
	return m, err
}

// DeleteMatch removes the match and, by cascade, its conversation. Swipes are kept so the
// two members never reappear in each other's discovery.
func (r *PGRepository) DeleteMatch(ctx context.Context, matchID string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM matches WHERE id = $1`, matchID)
	return err
}
