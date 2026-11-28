package safety

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrUserNotFound = errors.New("user not found")

// ReviewThreshold is the number of distinct people with open reports after
// which a profile is withdrawn from discovery until a moderator reviews it.
const ReviewThreshold = 3

type blockedRow struct {
	UserID    string
	FirstName string
	PhotoKey  *string
	BlockedAt time.Time
}

type Repository interface {
	Block(ctx context.Context, blockerID, blockedID string) (removedMatchID string, err error)
	Unblock(ctx context.Context, blockerID, blockedID string) error
	ListBlocks(ctx context.Context, blockerID string) ([]blockedRow, error)
	Report(ctx context.Context, reporterID, reportedID, reason, details string) (reportID, removedMatchID string, err error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

// blockTx inserts the block, removes any match (cascading to the
// conversation) and drops notifications caused by the blocked person.
func blockTx(ctx context.Context, tx pgx.Tx, blockerID, blockedID string) (string, error) {
	low, high := blockerID, blockedID
	if high < low {
		low, high = high, low
	}
	// Same pair lock as matching.RecordSwipe: a like in flight cannot create
	// a match after this block commits.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "pair:"+low+":"+high); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO blocks (blocker_id, blocked_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
	`, blockerID, blockedID); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return "", ErrUserNotFound
		}
		return "", err
	}
	var matchID string
	err := tx.QueryRow(ctx, `
		DELETE FROM matches WHERE user_a_id = $1 AND user_b_id = $2 RETURNING id
	`, low, high).Scan(&matchID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM notifications WHERE user_id = $1 AND actor_id = $2`, blockerID, blockedID); err != nil {
		return "", err
	}
	return matchID, nil
}

func (r *PGRepository) Block(ctx context.Context, blockerID, blockedID string) (string, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	matchID, err := blockTx(ctx, tx, blockerID, blockedID)
	if err != nil {
		return "", err
	}
	return matchID, tx.Commit(ctx)
}

func (r *PGRepository) Unblock(ctx context.Context, blockerID, blockedID string) error {
	_, err := r.dbPool.Exec(ctx, `DELETE FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, blockerID, blockedID)
	return err
}

func (r *PGRepository) ListBlocks(ctx context.Context, blockerID string) ([]blockedRow, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT b.blocked_id, p.first_name, ph.storage_key, b.created_at
		FROM blocks b
		JOIN profiles p ON p.user_id = b.blocked_id
		LEFT JOIN LATERAL (SELECT storage_key FROM photos WHERE user_id = b.blocked_id ORDER BY position LIMIT 1) ph ON TRUE
		WHERE b.blocker_id = $1
		ORDER BY b.created_at DESC
		LIMIT 500
	`, blockerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (blockedRow, error) {
		var b blockedRow
		err := row.Scan(&b.UserID, &b.FirstName, &b.PhotoKey, &b.BlockedAt)
		return b, err
	})
}

// Report stores the report, blocks the reported user for the reporter and
// withdraws the profile from discovery once enough people reported it.
func (r *PGRepository) Report(ctx context.Context, reporterID, reportedID, reason, details string) (string, string, error) {
	tx, err := r.dbPool.Begin(ctx)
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
		INSERT INTO reports (reporter_id, reported_id, reason, details) VALUES ($1, $2, $3, $4)
		ON CONFLICT (reporter_id, reported_id) WHERE status = 'open'
		DO UPDATE SET reason = EXCLUDED.reason, details = EXCLUDED.details
		RETURNING id
	`, reporterID, reportedID, reason, details).Scan(&reportID)
	if err != nil {
		return "", "", err
	}

	matchID, err := blockTx(ctx, tx, reporterID, reportedID)
	if err != nil {
		return "", "", err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE profiles SET under_review = TRUE
		WHERE user_id = $1 AND NOT under_review
		  AND (SELECT COUNT(DISTINCT reporter_id) FROM reports WHERE reported_id = $1 AND status = 'open') >= $2
	`, reportedID, ReviewThreshold); err != nil {
		return "", "", err
	}
	return reportID, matchID, tx.Commit(ctx)
}
