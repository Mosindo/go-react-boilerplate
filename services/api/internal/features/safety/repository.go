package safety

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrBlockNotFound = errors.New("block not found")
	ErrSelf          = errors.New("cannot target yourself")
	ErrInvalidReason = errors.New("invalid report reason")
	ErrDetailsLength = errors.New("details must be 1000 characters or less")
)

type Repository interface {
	Block(ctx context.Context, blockerID, blockedID string) ([]string, error)
	Unblock(ctx context.Context, blockerID, blockedID string) error
	ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, error)
	Report(ctx context.Context, reporterID, reportedID, reason, details string) (string, []string, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

// blockTx creates the block and deletes any match between the two users. It
// returns the ids of the removed matches so clients can be notified.
func blockTx(ctx context.Context, tx pgx.Tx, blockerID, blockedID string) ([]string, error) {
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
	rows, err := tx.Query(ctx, `
		DELETE FROM matches
		WHERE user_low = LEAST($1::uuid, $2::uuid) AND user_high = GREATEST($1::uuid, $2::uuid)
		RETURNING id
	`, blockerID, blockedID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (r *PGRepository) Block(ctx context.Context, blockerID, blockedID string) ([]string, error) {
	var removed []string
	err := pgx.BeginFunc(ctx, r.dbPool, func(tx pgx.Tx) error {
		var err error
		removed, err = blockTx(ctx, tx, blockerID, blockedID)
		return err
	})
	return removed, err
}

func (r *PGRepository) Unblock(ctx context.Context, blockerID, blockedID string) error {
	tag, err := r.dbPool.Exec(ctx, `DELETE FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, blockerID, blockedID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrBlockNotFound
	}
	return nil
}

func (r *PGRepository) ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT b.blocked_id, COALESCE(p.first_name, 'Unknown'), b.created_at
		FROM blocks b
		LEFT JOIN profiles p ON p.user_id = b.blocked_id
		WHERE b.blocker_id = $1
		ORDER BY b.created_at DESC
		LIMIT 500
	`, blockerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[BlockedUser])
}

// Report stores the report and blocks the reported user in one transaction.
func (r *PGRepository) Report(ctx context.Context, reporterID, reportedID, reason, details string) (string, []string, error) {
	var reportID string
	var removed []string
	err := pgx.BeginFunc(ctx, r.dbPool, func(tx pgx.Tx) error {
		var err error
		removed, err = blockTx(ctx, tx, reporterID, reportedID)
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			INSERT INTO reports (reporter_id, reported_id, reason, details) VALUES ($1, $2, $3, $4)
			RETURNING id
		`, reporterID, reportedID, reason, details).Scan(&reportID)
	})
	return reportID, removed, err
}
