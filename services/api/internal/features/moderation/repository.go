package moderation

import (
	"context"
	"errors"

	"example.com/api/internal/features/matches"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRepositoryUserNotFound   = errors.New("user not found")
	ErrRepositoryAlreadyPending = errors.New("report already open")
)

type Repository interface {
	Block(ctx context.Context, blockerID, blockedID string) (*matches.RemovedMatch, error)
	Unblock(ctx context.Context, blockerID, blockedID string) error
	ListBlocks(ctx context.Context, blockerID string, limit int) ([]StoredBlock, error)
	Report(ctx context.Context, reporterID, reportedID, reason, details string) (*matches.RemovedMatch, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func userExists(ctx context.Context, tx pgx.Tx, userID string) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, userID).Scan(&ok)
	return ok, err
}

// blockInTx records the block and removes any match/conversation between the
// two members, in the same transaction.
func blockInTx(ctx context.Context, tx pgx.Tx, blockerID, blockedID string) (*matches.RemovedMatch, error) {
	if err := matches.LockPair(ctx, tx, blockerID, blockedID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO blocks (blocker_id, blocked_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
	`, blockerID, blockedID); err != nil {
		return nil, err
	}
	removed, ok, err := matches.DeleteMatchBetween(ctx, tx, blockerID, blockedID)
	if err != nil || !ok {
		return nil, err
	}
	return &removed, nil
}

func (r *PGRepository) Block(ctx context.Context, blockerID, blockedID string) (*matches.RemovedMatch, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	ok, err := userExists(ctx, tx, blockedID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrRepositoryUserNotFound
	}
	removed, err := blockInTx(ctx, tx, blockerID, blockedID)
	if err != nil {
		return nil, err
	}
	return removed, tx.Commit(ctx)
}

func (r *PGRepository) Unblock(ctx context.Context, blockerID, blockedID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, blockerID, blockedID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRepositoryUserNotFound
	}
	return nil
}

func (r *PGRepository) ListBlocks(ctx context.Context, blockerID string, limit int) ([]StoredBlock, error) {
	rows, err := r.db.Query(ctx, `
		SELECT blocked_id::text, created_at FROM blocks
		WHERE blocker_id = $1 ORDER BY created_at DESC LIMIT $2
	`, blockerID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (StoredBlock, error) {
		var b StoredBlock
		err := row.Scan(&b.UserID, &b.BlockedAt)
		return b, err
	})
}

// Report stores the report, blocks the reported member for the reporter, and
// hides the reported profile once enough distinct members reported it.
func (r *PGRepository) Report(ctx context.Context, reporterID, reportedID, reason, details string) (*matches.RemovedMatch, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	ok, err := userExists(ctx, tx, reportedID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrRepositoryUserNotFound
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO reports (reporter_id, reported_user_id, reason, details)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (reporter_id, reported_user_id) WHERE status = 'open' DO NOTHING
	`, reporterID, reportedID, reason, details)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrRepositoryAlreadyPending
	}

	removed, err := blockInTx(ctx, tx, reporterID, reportedID)
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE profiles SET moderation_hidden = TRUE, updated_at = NOW()
		WHERE user_id = $1 AND NOT moderation_hidden AND (
			SELECT COUNT(DISTINCT reporter_id) FROM reports
			WHERE reported_user_id = $1 AND status = 'open'
		) >= $2
	`, reportedID, AutoHideThreshold); err != nil {
		return nil, err
	}
	return removed, tx.Commit(ctx)
}
