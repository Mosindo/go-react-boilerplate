package safety

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	// Block records the block and deletes any match (and its conversation).
	// It returns the removed match id, if any.
	Block(ctx context.Context, blockerID, blockedID string) (removedMatchID string, err error)
	Unblock(ctx context.Context, blockerID, blockedID string) error
	ListBlocked(ctx context.Context, blockerID string, limit, offset int) ([]BlockedUser, error)
	Report(ctx context.Context, reporterID, reportedID, reason, details string, flagThreshold int) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func block(ctx context.Context, tx pgx.Tx, blockerID, blockedID string) (string, error) {
	// Same pair lock as matching.RecordSwipe: serializes block vs. like.
	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtextextended(LEAST($1::text, $2::text) || ':' || GREATEST($1::text, $2::text), 0))
	`, blockerID, blockedID); err != nil {
		return "", err
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO blocks (blocker_id, blocked_id) VALUES ($1, $2)
		ON CONFLICT (blocker_id, blocked_id) DO NOTHING
	`, blockerID, blockedID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return "", ErrUserNotFound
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
	return matchID, nil
}

func (r *PGRepository) Block(ctx context.Context, blockerID, blockedID string) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	matchID, err := block(ctx, tx, blockerID, blockedID)
	if err != nil {
		return "", err
	}
	return matchID, tx.Commit(ctx)
}

func (r *PGRepository) Unblock(ctx context.Context, blockerID, blockedID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, blockerID, blockedID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotBlocked
	}
	return nil
}

func (r *PGRepository) ListBlocked(ctx context.Context, blockerID string, limit, offset int) ([]BlockedUser, error) {
	rows, err := r.db.Query(ctx, `
		SELECT b.blocked_id, COALESCE(p.first_name, ''), b.created_at
		FROM blocks b
		LEFT JOIN profiles p ON p.user_id = b.blocked_id
		WHERE b.blocker_id = $1
		ORDER BY b.created_at DESC
		LIMIT $2 OFFSET $3
	`, blockerID, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (BlockedUser, error) {
		var b BlockedUser
		err := row.Scan(&b.UserID, &b.FirstName, &b.BlockedAt)
		return b, err
	})
}

// Report files the report, blocks the reported user (a report always implies
// a block, for the reporter's safety) and flags the profile once enough
// distinct people reported it.
func (r *PGRepository) Report(ctx context.Context, reporterID, reportedID, reason, details string, flagThreshold int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		INSERT INTO reports (reporter_id, reported_id, reason, details)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (reporter_id, reported_id) DO NOTHING
	`, reporterID, reportedID, reason, details)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrUserNotFound
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrAlreadyReport
	}
	if _, err := block(ctx, tx, reporterID, reportedID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE profiles SET moderation_status = 'flagged'
		WHERE user_id = $1
		  AND moderation_status = 'ok'
		  AND (
			-- Only credible reporters count: a complete profile and a real
			-- interaction with the reported person (a swipe either way).
			SELECT COUNT(DISTINCT r.reporter_id)
			FROM reports r
			WHERE r.reported_id = $1 AND r.status = 'open'
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = r.reporter_id)
			  AND EXISTS (SELECT 1 FROM preferences pr WHERE pr.user_id = r.reporter_id)
			  AND EXISTS (
				SELECT 1 FROM swipes s
				WHERE (s.swiper_id = r.reporter_id AND s.target_id = $1)
				   OR (s.swiper_id = $1 AND s.target_id = r.reporter_id)
			  )
		  ) >= $2
	`, reportedID, flagThreshold); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
