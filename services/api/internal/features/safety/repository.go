package safety

import (
	"context"
	"errors"

	"example.com/api/internal/platform/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoUserNotFound = errors.New("safety: user not found")

// AutoHideReportThreshold is the number of distinct open reports after which
// a profile is automatically removed from discovery pending moderation.
const AutoHideReportThreshold = 3

type Repository interface {
	Block(ctx context.Context, blockerID, blockedID string) (endedMatchID *string, err error)
	Unblock(ctx context.Context, blockerID, blockedID string) error
	ListBlocks(ctx context.Context, blockerID string) ([]blockedRow, error)
	ListEndedMatches(ctx context.Context, userID string) ([]EndedMatch, error)
	Report(ctx context.Context, reporterID, reportedID, reason, details string) (endedMatchID *string, err error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// Block records the block and ends any active match between the two users
// in the same transaction.
func (r *PGRepository) Block(ctx context.Context, blockerID, blockedID string) (*string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if err := blockTx(ctx, tx, blockerID, blockedID); err != nil {
		return nil, err
	}
	matchID, err := endMatchTx(ctx, tx, blockerID, blockedID)
	if err != nil {
		return nil, err
	}
	return matchID, tx.Commit(ctx)
}

func blockTx(ctx context.Context, tx pgx.Tx, blockerID, blockedID string) error {
	if err := db.LockUserPair(ctx, tx, blockerID, blockedID); err != nil {
		return err
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, blockedID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return errRepoUserNotFound
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO blocks (blocker_id, blocked_id) VALUES ($1, $2)
		ON CONFLICT (blocker_id, blocked_id) DO NOTHING
	`, blockerID, blockedID)
	return err
}

func endMatchTx(ctx context.Context, tx pgx.Tx, userID, otherID string) (*string, error) {
	var matchID string
	err := tx.QueryRow(ctx, `
		UPDATE matches SET unmatched_at = NOW(), unmatched_by = $1
		WHERE user_a_id = LEAST($1::uuid, $2::uuid) AND user_b_id = GREATEST($1::uuid, $2::uuid)
		  AND unmatched_at IS NULL
		RETURNING id
	`, userID, otherID).Scan(&matchID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &matchID, nil
}

func (r *PGRepository) Unblock(ctx context.Context, blockerID, blockedID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, blockerID, blockedID)
	return err
}

func (r *PGRepository) ListBlocks(ctx context.Context, blockerID string) ([]blockedRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT b.blocked_id, COALESCE(p.first_name, ''), b.created_at,
		       (SELECT ph.id::text FROM photos ph WHERE ph.user_id = b.blocked_id ORDER BY ph.position LIMIT 1)
		FROM blocks b
		LEFT JOIN profiles p ON p.user_id = b.blocked_id
		WHERE b.blocker_id = $1
		ORDER BY b.created_at DESC
		LIMIT 500
	`, blockerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (blockedRow, error) {
		var b blockedRow
		err := row.Scan(&b.UserID, &b.FirstName, &b.BlockedAt, &b.PhotoID)
		return b, err
	})
}

// ListEndedMatches returns the matches that ended in the last 30 days with
// people the user has not blocked (blocking includes reporting).
func (r *PGRepository) ListEndedMatches(ctx context.Context, userID string) ([]EndedMatch, error) {
	rows, err := r.db.Query(ctx, `
		SELECT m.id, p.user_id, p.first_name, m.created_at, m.unmatched_at
		FROM matches m
		JOIN profiles p ON p.user_id = CASE WHEN m.user_a_id = $1 THEN m.user_b_id ELSE m.user_a_id END
		WHERE (m.user_a_id = $1 OR m.user_b_id = $1)
		  AND m.unmatched_at > NOW() - INTERVAL '30 days'
		  AND NOT EXISTS (SELECT 1 FROM blocks b WHERE b.blocker_id = $1 AND b.blocked_id = p.user_id)
		ORDER BY m.unmatched_at DESC, m.id
		LIMIT 100
	`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (EndedMatch, error) {
		var m EndedMatch
		err := row.Scan(&m.MatchID, &m.UserID, &m.FirstName, &m.MatchedAt, &m.EndedAt)
		return m, err
	})
}

// ReportedMessages returns the latest messages exchanged between the two
// people of a report, oldest first. Used by cmd/moderate; nothing else gives
// access to a conversation one does not belong to.
func (r *PGRepository) ReportedMessages(ctx context.Context, reportID string, limit int) ([]ReportedMessage, error) {
	rows, err := r.db.Query(ctx, `
		SELECT from_reported, body, created_at FROM (
			SELECT msg.id, msg.sender_id = r.reported_id AS from_reported, msg.body, msg.created_at
			FROM reports r
			JOIN matches m ON m.user_a_id = LEAST(r.reporter_id, r.reported_id)
			              AND m.user_b_id = GREATEST(r.reporter_id, r.reported_id)
			JOIN conversations c ON c.match_id = m.id
			JOIN messages msg ON msg.conversation_id = c.id
			WHERE r.id = $1 AND r.reporter_id IS NOT NULL AND r.reported_id IS NOT NULL
			ORDER BY msg.created_at DESC, msg.id DESC
			LIMIT $2
		) latest
		ORDER BY created_at, id
	`, reportID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (ReportedMessage, error) {
		var m ReportedMessage
		err := row.Scan(&m.FromReported, &m.Body, &m.CreatedAt)
		return m, err
	})
}

// Report stores a moderation report (one per reporter/reported pair) and
// blocks the reported user. It returns the match it ended, if any.
func (r *PGRepository) Report(ctx context.Context, reporterID, reportedID, reason, details string) (*string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if err := blockTx(ctx, tx, reporterID, reportedID); err != nil {
		return nil, err
	}
	matchID, err := endMatchTx(ctx, tx, reporterID, reportedID)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO reports (reporter_id, reported_id, reason, details) VALUES ($1, $2, $3, $4)
		ON CONFLICT (reporter_id, reported_id) WHERE reporter_id IS NOT NULL AND reported_id IS NOT NULL
		DO UPDATE SET reason = EXCLUDED.reason, details = EXCLUDED.details, status = 'open', created_at = NOW()
	`, reporterID, reportedID, reason, details); err != nil {
		return nil, err
	}
	// Safety net: a profile reported by several distinct members is hidden
	// from discovery until a moderator lifts the hold (see cmd/moderate). The hold is
	// independent from is_visible, which the user controls.
	if _, err := tx.Exec(ctx, `
		UPDATE profiles SET moderation_hidden_at = NOW(), updated_at = NOW()
		WHERE user_id = $1 AND moderation_hidden_at IS NULL
		  AND (SELECT count(DISTINCT reporter_id) FROM reports WHERE reported_id = $1 AND status = 'open') >= $2
	`, reportedID, AutoHideReportThreshold); err != nil {
		return nil, err
	}
	return matchID, tx.Commit(ctx)
}

// Restore lifts the moderation hold after a review and dismisses the reports
// that caused it; left open, they would hide the profile again at the very
// next report. Used by cmd/moderate.
func (r *PGRepository) Restore(ctx context.Context, userID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `
		UPDATE profiles SET moderation_hidden_at = NULL, updated_at = NOW() WHERE user_id = $1
	`, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errRepoUserNotFound
	}
	if _, err := tx.Exec(ctx, `
		UPDATE reports SET status = 'dismissed', reviewed_at = NOW() WHERE reported_id = $1 AND status = 'open'
	`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
