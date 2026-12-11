package safety

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoNotFound = errors.New("not found")

type Repository interface {
	UserExists(ctx context.Context, userID string) (bool, error)
	Block(ctx context.Context, blockerID, blockedID string) (removedMatchID string, err error)
	Unblock(ctx context.Context, blockerID, blockedID string) error
	ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, error)
	Report(ctx context.Context, reporterID, reportedID, reason, details string) (removedMatchID string, err error)
}

type PGRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) *PGRepository {
	return &PGRepository{pool: pool}
}

func (r *PGRepository) UserExists(ctx context.Context, userID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, userID).Scan(&ok)
	return ok, err
}

// blockTx records the block and deletes any match (and its conversation) between the members.
func blockTx(ctx context.Context, tx pgx.Tx, blockerID, blockedID string) (string, error) {
	// Same per-pair lock as matching.RecordSwipe: a concurrent like cannot recreate the match.
	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtextextended('pair:' || LEAST($1::uuid, $2::uuid)::text || ':' || GREATEST($1::uuid, $2::uuid)::text, 0))
	`, blockerID, blockedID); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO blocks (blocker_id, blocked_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
	`, blockerID, blockedID); err != nil {
		return "", err
	}
	var matchID string
	err := tx.QueryRow(ctx, `
		DELETE FROM matches
		WHERE user_a_id = LEAST($1::uuid, $2::uuid) AND user_b_id = GREATEST($1::uuid, $2::uuid)
		RETURNING id
	`, blockerID, blockedID).Scan(&matchID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return matchID, err
}

func (r *PGRepository) Block(ctx context.Context, blockerID, blockedID string) (string, error) {
	tx, err := r.pool.Begin(ctx)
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
	tag, err := r.pool.Exec(ctx, `DELETE FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, blockerID, blockedID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errRepoNotFound
	}
	return nil
}

func (r *PGRepository) ListBlocks(ctx context.Context, blockerID string) ([]BlockedUser, error) {
	rows, err := r.pool.Query(ctx, `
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

// Report stores the report with the latest messages of the conversation as evidence (captured
// before the conversation is deleted), then blocks the reported member.
func (r *PGRepository) Report(ctx context.Context, reporterID, reportedID, reason, details string) (string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT msg.sender_id, msg.body, msg.created_at
		FROM matches m
		JOIN messages msg ON msg.match_id = m.id
		WHERE m.user_a_id = LEAST($1::uuid, $2::uuid) AND m.user_b_id = GREATEST($1::uuid, $2::uuid)
		ORDER BY msg.created_at DESC
		LIMIT 50
	`, reporterID, reportedID)
	if err != nil {
		return "", err
	}
	evidence, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (evidenceMessage, error) {
		var e evidenceMessage
		err := row.Scan(&e.SenderID, &e.Body, &e.CreatedAt)
		return e, err
	})
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(evidence)
	if err != nil {
		return "", err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO reports (reporter_id, reported_user_id, reason, details, evidence)
		VALUES ($1, $2, $3, $4, $5)
	`, reporterID, reportedID, reason, details, payload); err != nil {
		return "", err
	}
	matchID, err := blockTx(ctx, tx, reporterID, reportedID)
	if err != nil {
		return "", err
	}
	return matchID, tx.Commit(ctx)
}
