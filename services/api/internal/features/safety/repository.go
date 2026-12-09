package safety

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrRepositoryUserNotFound = errors.New("user not found")

type Repository interface {
	Block(ctx context.Context, blockerID, blockedID string) (removedMatchID string, err error)
	Unblock(ctx context.Context, blockerID, blockedID string) error
	ListBlocks(ctx context.Context, blockerID string, limit int) ([]BlockedUser, error)
	Report(ctx context.Context, reporterID, reportedID, reason, details string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// Block records the block and removes any match between the two members
// (cascading to the conversation and its messages).
func (r *PGRepository) Block(ctx context.Context, blockerID, blockedID string) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Same pair lock as matching.Swipe: a like racing with this block can
	// never create a match after the block is committed.
	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtextextended(LEAST($1::text, $2::text) || ':' || GREATEST($1::text, $2::text), 0))
	`, blockerID, blockedID); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO blocks (blocker_id, blocked_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
	`, blockerID, blockedID); err != nil {
		if isFKViolation(err) {
			return "", ErrRepositoryUserNotFound
		}
		return "", err
	}
	var matchID string
	err = tx.QueryRow(ctx, `
		DELETE FROM matches
		WHERE user_a_id = LEAST($1::uuid, $2::uuid) AND user_b_id = GREATEST($1::uuid, $2::uuid)
		RETURNING id
	`, blockerID, blockedID).Scan(&matchID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	return matchID, tx.Commit(ctx)
}

func (r *PGRepository) Unblock(ctx context.Context, blockerID, blockedID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, blockerID, blockedID)
	return err
}

func (r *PGRepository) ListBlocks(ctx context.Context, blockerID string, limit int) ([]BlockedUser, error) {
	rows, err := r.db.Query(ctx, `
		SELECT b.blocked_id, COALESCE(p.first_name, ''), b.created_at
		FROM blocks b
		LEFT JOIN profiles p ON p.user_id = b.blocked_id
		WHERE b.blocker_id = $1
		ORDER BY b.created_at DESC
		LIMIT $2
	`, blockerID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (BlockedUser, error) {
		var b BlockedUser
		return b, row.Scan(&b.UserID, &b.FirstName, &b.BlockedAt)
	})
}

// Report stores a moderation report. Reporting the same member twice keeps
// the first report (idempotent) but appends new details if provided.
func (r *PGRepository) Report(ctx context.Context, reporterID, reportedID, reason, details string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO reports (reporter_id, reported_id, reason, details, evidence)
		VALUES ($1, $2, $3, $4, (
			SELECT COALESCE(jsonb_agg(jsonb_build_object('senderId', e.sender_id, 'body', e.body, 'createdAt', e.created_at) ORDER BY e.created_at), '[]'::jsonb)
			FROM (
				SELECT msg.sender_id, msg.body, msg.created_at
				FROM matches m
				JOIN conversations c ON c.match_id = m.id
				JOIN messages msg ON msg.conversation_id = c.id
				WHERE m.user_a_id = LEAST($1::uuid, $2::uuid) AND m.user_b_id = GREATEST($1::uuid, $2::uuid)
				ORDER BY msg.created_at DESC
				LIMIT 200
			) e
		))
		ON CONFLICT (reporter_id, reported_id) WHERE reporter_id IS NOT NULL AND reported_id IS NOT NULL
		DO UPDATE SET
			details = LEFT(reports.details || CASE WHEN EXCLUDED.details <> '' THEN E'\n---\n' || EXCLUDED.details ELSE '' END, 1000),
			evidence = CASE WHEN EXCLUDED.evidence = '[]'::jsonb THEN reports.evidence ELSE EXCLUDED.evidence END
	`, reporterID, reportedID, reason, details)
	if isFKViolation(err) {
		return ErrRepositoryUserNotFound
	}
	return err
}

func isFKViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}
