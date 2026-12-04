package safety

import (
	"context"
	"errors"

	"example.com/api/internal/features/matching"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrSelf         = errors.New("cannot target yourself")
)

type Repository interface {
	Block(ctx context.Context, blockerID, blockedID string) (*matching.Match, error)
	Unblock(ctx context.Context, blockerID, blockedID string) error
	ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, []string, error)
	Report(ctx context.Context, reporterID, reportedID, reason, details string) (string, *matching.Match, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

// blockTx records the block and ends any active match (and its conversation).
func blockTx(ctx context.Context, tx pgx.Tx, blockerID, blockedID string) (*matching.Match, error) {
	// Same pair lock as swipes: a block can never interleave with a
	// concurrent like that would otherwise create a match afterwards.
	if err := matching.LockPair(ctx, tx, blockerID, blockedID); err != nil {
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
		INSERT INTO blocks (blocker_id, blocked_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
	`, blockerID, blockedID); err != nil {
		return nil, err
	}
	return matching.EndMatchTx(ctx, tx, blockerID, blockedID, blockerID)
}

func (r *PGRepository) Block(ctx context.Context, blockerID, blockedID string) (*matching.Match, error) {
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
	tag, err := r.dbPool.Exec(ctx, `DELETE FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, blockerID, blockedID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *PGRepository) ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, []string, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT b.blocked_id, COALESCE(p.first_name, ''), b.created_at,
		       COALESCE((SELECT ph.storage_key FROM photos ph WHERE ph.user_id = b.blocked_id ORDER BY ph.position LIMIT 1), '')
		FROM blocks b
		LEFT JOIN profiles p ON p.user_id = b.blocked_id
		WHERE b.blocker_id = $1
		ORDER BY b.created_at DESC
		LIMIT 500
	`, blockerID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	blocks := []BlockedUser{}
	keys := []string{}
	for rows.Next() {
		var b BlockedUser
		var key string
		if err := rows.Scan(&b.ID, &b.FirstName, &b.BlockedAt, &key); err != nil {
			return nil, nil, err
		}
		blocks = append(blocks, b)
		keys = append(keys, key)
	}
	return blocks, keys, rows.Err()
}

// Report stores the report, blocks the reported user for the reporter, and
// puts the account under review once enough distinct people reported it.
func (r *PGRepository) Report(ctx context.Context, reporterID, reportedID, reason, details string) (string, *matching.Match, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return "", nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	ended, err := blockTx(ctx, tx, reporterID, reportedID)
	if err != nil {
		return "", nil, err
	}
	var reportID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO reports (reporter_id, reported_id, reason, details) VALUES ($1, $2, $3, $4) RETURNING id
	`, reporterID, reportedID, reason, details).Scan(&reportID); err != nil {
		return "", nil, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE users SET status = 'under_review', updated_at = NOW()
		WHERE id = $1 AND status = 'active'
		  AND (SELECT COUNT(DISTINCT reporter_id) FROM reports
		       WHERE reported_id = $1 AND created_at > NOW() - INTERVAL '30 days') >= $2
	`, reportedID, ReviewThreshold); err != nil {
		return "", nil, err
	}
	return reportID, ended, tx.Commit(ctx)
}
