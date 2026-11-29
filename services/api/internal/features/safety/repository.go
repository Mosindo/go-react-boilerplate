package safety

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrSelfTarget   = errors.New("you cannot do this on your own profile")
	ErrUserNotFound = errors.New("user not found")
	ErrNotBlocked   = errors.New("user is not blocked")
)

type Repository interface {
	Block(ctx context.Context, blockerID, blockedID string) (*EndedMatch, error)
	Unblock(ctx context.Context, blockerID, blockedID string) error
	ListBlocks(ctx context.Context, blockerID string, limit, offset int) ([]blockRow, error)
	Report(ctx context.Context, reporterID, reportedID, reason, details string) (string, *EndedMatch, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

// blockTx inserts the block and removes any match between the pair (the
// conversation delete cascades to the match and its messages).
func pairKey(a, b string) string {
	if a < b {
		return a + ":" + b
	}
	return b + ":" + a
}

func blockTx(ctx context.Context, tx pgx.Tx, blockerID, blockedID string) (*EndedMatch, error) {
	// Same lock as matching.Decide: a like and a block on the same pair are
	// serialised, so a match can never be created next to a block.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('pair:' || $1, 0))`, pairKey(blockerID, blockedID)); err != nil {
		return nil, err
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, blockedID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrUserNotFound
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO blocks (blocker_user_id, blocked_user_id) VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, blockerID, blockedID); err != nil {
		return nil, err
	}
	// Drop notifications that mention the other person (likes, matches).
	if _, err := tx.Exec(ctx, `
		DELETE FROM notifications
		WHERE (user_id::text = $1 AND data->>'userId' = $2)
		   OR (user_id::text = $2 AND data->>'userId' = $1)
	`, blockerID, blockedID); err != nil {
		return nil, err
	}
	var ended EndedMatch
	err := tx.QueryRow(ctx, `
		WITH target AS (
			SELECT id, conversation_id FROM matches
			WHERE (user_a_id = $1 AND user_b_id = $2) OR (user_a_id = $2 AND user_b_id = $1)
		), deleted AS (
			DELETE FROM conversations c USING target t WHERE c.id = t.conversation_id
		)
		SELECT id, conversation_id FROM target
	`, blockerID, blockedID).Scan(&ended.MatchID, &ended.ConversationID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ended, nil
}

func (r *PGRepository) Block(ctx context.Context, blockerID, blockedID string) (*EndedMatch, error) {
	if blockerID == blockedID {
		return nil, ErrSelfTarget
	}
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	ended, err := blockTx(ctx, tx, blockerID, blockedID)
	if err != nil {
		return nil, err
	}
	return ended, tx.Commit(ctx)
}

func (r *PGRepository) Unblock(ctx context.Context, blockerID, blockedID string) error {
	tag, err := r.dbPool.Exec(ctx, `
		DELETE FROM blocks WHERE blocker_user_id = $1 AND blocked_user_id = $2
	`, blockerID, blockedID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotBlocked
	}
	return nil
}

func (r *PGRepository) ListBlocks(ctx context.Context, blockerID string, limit, offset int) ([]blockRow, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT b.blocked_user_id, COALESCE(p.first_name, ''), b.created_at
		FROM blocks b
		LEFT JOIN profiles p ON p.user_id = b.blocked_user_id
		WHERE b.blocker_user_id = $1
		ORDER BY b.created_at DESC
		LIMIT $2 OFFSET $3
	`, blockerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]blockRow, 0)
	for rows.Next() {
		var b blockRow
		if err := rows.Scan(&b.UserID, &b.FirstName, &b.BlockedAt); err != nil {
			return nil, err
		}
		items = append(items, b)
	}
	return items, rows.Err()
}

// Report stores the report and blocks the reported user in the same
// transaction: someone you report should never reach you again.
func (r *PGRepository) Report(ctx context.Context, reporterID, reportedID, reason, details string) (string, *EndedMatch, error) {
	if reporterID == reportedID {
		return "", nil, ErrSelfTarget
	}
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return "", nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	ended, err := blockTx(ctx, tx, reporterID, reportedID)
	if err != nil {
		return "", nil, err
	}
	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO reports (reporter_user_id, reported_user_id, reason, details)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, reporterID, reportedID, reason, details).Scan(&id); err != nil {
		return "", nil, err
	}
	return id, ended, tx.Commit(ctx)
}
