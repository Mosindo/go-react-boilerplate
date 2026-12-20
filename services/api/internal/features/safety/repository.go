package safety

import (
	"context"
	"errors"

	"example.com/api/internal/features/notifications"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrNotFound     = errors.New("block not found")
)

type Repository interface {
	// Block records the block and removes any match between the two users.
	// It returns the removed conversation id, if any.
	Block(ctx context.Context, blockerID, blockedID string) (string, error)
	Unblock(ctx context.Context, blockerID, blockedID string) error
	ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, error)
	// Report stores the report (idempotent per open pair), blocks the user and
	// flags the profile for review past the threshold.
	Report(ctx context.Context, reporterID, reportedID, reason, details string, threshold int) (reportID, removedConversationID string, err error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func blockTx(ctx context.Context, tx pgx.Tx, blockerID, blockedID string) (string, error) {
	if _, err := tx.Exec(ctx, `
		INSERT INTO blocks (blocker_id, blocked_id) VALUES ($1, $2)
		ON CONFLICT (blocker_id, blocked_id) DO NOTHING
	`, blockerID, blockedID); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return "", ErrUserNotFound
		}
		return "", err
	}
	var conversationID string
	err := tx.QueryRow(ctx, `
		DELETE FROM matches m
		USING conversations c
		WHERE c.match_id = m.id
		  AND m.user_low_id = LEAST($1::uuid, $2::uuid)
		  AND m.user_high_id = GREATEST($1::uuid, $2::uuid)
		RETURNING c.id
	`, blockerID, blockedID).Scan(&conversationID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if err := notifications.DeleteForConversation(ctx, tx, conversationID); err != nil {
		return "", err
	}
	return conversationID, nil
}

func (r *PGRepository) Block(ctx context.Context, blockerID, blockedID string) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	conversationID, err := blockTx(ctx, tx, blockerID, blockedID)
	if err != nil {
		return "", err
	}
	// Drop "liked you" notifications from the blocked person.
	if _, err := tx.Exec(ctx, `
		DELETE FROM notifications WHERE user_id = $1 AND data->>'userId' = $2
	`, blockerID, blockedID); err != nil {
		return "", err
	}
	return conversationID, tx.Commit(ctx)
}

func (r *PGRepository) Unblock(ctx context.Context, blockerID, blockedID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, blockerID, blockedID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PGRepository) ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, error) {
	rows, err := r.db.Query(ctx, `
		SELECT b.blocked_id, COALESCE(p.first_name, ''), b.created_at
		FROM blocks b
		LEFT JOIN profiles p ON p.user_id = b.blocked_id
		WHERE b.blocker_id = $1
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

func (r *PGRepository) Report(ctx context.Context, reporterID, reportedID, reason, details string, threshold int) (string, string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback(ctx)

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, reportedID).Scan(&exists); err != nil {
		return "", "", err
	}
	if !exists {
		return "", "", ErrUserNotFound
	}

	var reportID string
	err = tx.QueryRow(ctx, `
		INSERT INTO reports (reporter_id, reported_id, reason, details)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (reporter_id, reported_id) WHERE status = 'open'
		DO UPDATE SET reason = EXCLUDED.reason, details = EXCLUDED.details
		RETURNING id
	`, reporterID, reportedID, reason, details).Scan(&reportID)
	if err != nil {
		return "", "", err
	}

	conversationID, err := blockTx(ctx, tx, reporterID, reportedID)
	if err != nil {
		return "", "", err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE profiles SET under_review = TRUE
		WHERE user_id = $1 AND NOT under_review
		  AND (SELECT COUNT(DISTINCT reporter_id) FROM reports WHERE reported_id = $1 AND status = 'open') >= $2
	`, reportedID, threshold); err != nil {
		return "", "", err
	}
	return reportID, conversationID, tx.Commit(ctx)
}
