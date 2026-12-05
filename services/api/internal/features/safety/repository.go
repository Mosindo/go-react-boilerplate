package safety

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoUserNotFound = errors.New("user not found")

type Repository interface {
	// Block records the block and dissolves any match (conversation and
	// messages cascade). It returns the removed match id, if any.
	Block(ctx context.Context, blockerID, blockedID string) (string, error)
	Unblock(ctx context.Context, blockerID, blockedID string) error
	ListBlocks(ctx context.Context, blockerID string) ([]storedBlock, error)
	ReportAndBlock(ctx context.Context, reporterID, reportedID, reason, details string) (string, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func blockTx(ctx context.Context, tx pgx.Tx, blockerID, blockedID string) (string, error) {
	// Same pair lock as swipes (matching/repository.go): a concurrent
	// reciprocal like cannot create a match after this block.
	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtextextended('pair:' || LEAST($1::TEXT, $2::TEXT) || ':' || GREATEST($1::TEXT, $2::TEXT), 0))
	`, blockerID, blockedID); err != nil {
		return "", err
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, blockedID).Scan(&exists); err != nil {
		return "", err
	}
	if !exists {
		return "", errRepoUserNotFound
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO blocks (blocker_id, blocked_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
	`, blockerID, blockedID); err != nil {
		return "", err
	}
	var matchID string
	err := tx.QueryRow(ctx, `
		DELETE FROM matches
		WHERE user_low_id = LEAST($1::UUID, $2::UUID) AND user_high_id = GREATEST($1::UUID, $2::UUID)
		RETURNING id
	`, blockerID, blockedID).Scan(&matchID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return matchID, err
}

func (r *PGRepository) Block(ctx context.Context, blockerID, blockedID string) (string, error) {
	var matchID string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var err error
		matchID, err = blockTx(ctx, tx, blockerID, blockedID)
		return err
	})
	return matchID, err
}

func (r *PGRepository) Unblock(ctx context.Context, blockerID, blockedID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, blockerID, blockedID)
	return err
}

func (r *PGRepository) ListBlocks(ctx context.Context, blockerID string) ([]storedBlock, error) {
	rows, err := r.db.Query(ctx, `
		SELECT blocked_id, created_at FROM blocks WHERE blocker_id = $1 ORDER BY created_at DESC LIMIT 500
	`, blockerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (storedBlock, error) {
		var b storedBlock
		err := row.Scan(&b.UserID, &b.BlockedAt)
		return b, err
	})
}

func (r *PGRepository) ReportAndBlock(ctx context.Context, reporterID, reportedID, reason, details string) (string, error) {
	var matchID string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var err error
		matchID, err = blockTx(ctx, tx, reporterID, reportedID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO reports (reporter_id, reported_id, reason, details) VALUES ($1, $2, $3, $4)
		`, reporterID, reportedID, reason, details)
		return err
	})
	return matchID, err
}
