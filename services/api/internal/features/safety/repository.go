package safety

import (
	"context"
	"errors"

	"example.com/api/internal/features/matching"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoUserNotFound = errors.New("user not found")

type Repository interface {
	Block(ctx context.Context, blockerID, blockedID string) (*endedMatch, error)
	Unblock(ctx context.Context, blockerID, blockedID string) error
	ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, error)
	Report(ctx context.Context, reporterID, reportedID, reason, details string) (string, *endedMatch, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) Block(ctx context.Context, blockerID, blockedID string) (*endedMatch, error) {
	var ended *endedMatch
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var err error
		ended, err = blockTx(ctx, tx, blockerID, blockedID)
		return err
	})
	return ended, err
}

// blockTx records the block (idempotently) and ends any active match between the two.
func blockTx(ctx context.Context, tx pgx.Tx, blockerID, blockedID string) (*endedMatch, error) {
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, blockedID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, errRepoUserNotFound
	}
	// Same pair lock as swipes: a concurrent reciprocal like cannot create a match after the block.
	if err := matching.LockPair(ctx, tx, blockerID, blockedID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO blocks (blocker_user_id, blocked_user_id) VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, blockerID, blockedID); err != nil {
		return nil, err
	}
	var e endedMatch
	err := tx.QueryRow(ctx, `
		UPDATE matches m SET ended_at = NOW(), ended_by_user_id = $1
		FROM conversations c
		WHERE c.match_id = m.id AND m.ended_at IS NULL
		  AND m.user_a_id = LEAST($1::uuid, $2::uuid) AND m.user_b_id = GREATEST($1::uuid, $2::uuid)
		RETURNING m.id, c.id
	`, blockerID, blockedID).Scan(&e.MatchID, &e.ConversationID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := matching.DeleteMatchNotifications(ctx, tx, e.MatchID); err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *PGRepository) Unblock(ctx context.Context, blockerID, blockedID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM blocks WHERE blocker_user_id = $1 AND blocked_user_id = $2`, blockerID, blockedID)
	return err
}

func (r *PGRepository) ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, error) {
	rows, err := r.db.Query(ctx, `
		SELECT b.blocked_user_id, COALESCE(p.first_name, ''), b.created_at
		FROM blocks b LEFT JOIN profiles p ON p.user_id = b.blocked_user_id
		WHERE b.blocker_user_id = $1
		ORDER BY b.created_at DESC
		LIMIT 500
	`, blockerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (BlockedUser, error) {
		var b BlockedUser
		err := row.Scan(&b.UserID, &b.FirstName, &b.BlockedAt)
		return b, err
	})
}

// Report stores the report and blocks the reported member in one transaction: someone who
// reports a profile should never see it again.
func (r *PGRepository) Report(ctx context.Context, reporterID, reportedID, reason, details string) (string, *endedMatch, error) {
	var id string
	var ended *endedMatch
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var err error
		ended, err = blockTx(ctx, tx, reporterID, reportedID)
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			INSERT INTO reports (reporter_user_id, reported_user_id, reason, details)
			VALUES ($1, $2, $3, $4) RETURNING id
		`, reporterID, reportedID, reason, details).Scan(&id)
	})
	return id, ended, err
}
