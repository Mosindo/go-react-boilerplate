package safety

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrSelfAction    = errors.New("you cannot do this on your own account")
	ErrInvalidReason = errors.New("invalid report reason")
	ErrDetailsLong   = errors.New("details must be at most 1000 characters")
	ErrNotBlocked    = errors.New("this member is not blocked")
)

// EndedMatch identifies a match closed because of a block.
type EndedMatch struct {
	MatchID        string
	ConversationID string
}

type Repository interface {
	UserExists(ctx context.Context, userID string) (bool, error)
	Block(ctx context.Context, blockerID, blockedID string) ([]EndedMatch, error)
	Unblock(ctx context.Context, blockerID, blockedID string) error
	ListBlocks(ctx context.Context, blockerID string, limit, offset int) ([]BlockedUser, error)
	CreateReport(ctx context.Context, reporterID, reportedID, reason, details string) (string, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) UserExists(ctx context.Context, userID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, userID).Scan(&ok)
	return ok, err
}

// Block is idempotent. It also ends any active match between the members so
// the conversation immediately becomes unreachable for both.
func (r *PGRepository) Block(ctx context.Context, blockerID, blockedID string) ([]EndedMatch, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO blocks (blocker_user_id, blocked_user_id) VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, blockerID, blockedID); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `
		UPDATE matches m
		SET unmatched_at = NOW(), unmatched_by_user_id = $1
		WHERE m.user_a_id = LEAST($1::uuid, $2::uuid) AND m.user_b_id = GREATEST($1::uuid, $2::uuid)
		  AND m.unmatched_at IS NULL
		RETURNING m.id, COALESCE((SELECT c.id::text FROM conversations c WHERE c.match_id = m.id), '')
	`, blockerID, blockedID)
	if err != nil {
		return nil, err
	}
	ended := make([]EndedMatch, 0, 1)
	for rows.Next() {
		var e EndedMatch
		if err := rows.Scan(&e.MatchID, &e.ConversationID); err != nil {
			rows.Close()
			return nil, err
		}
		ended = append(ended, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ended, tx.Commit(ctx)
}

func (r *PGRepository) Unblock(ctx context.Context, blockerID, blockedID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM blocks WHERE blocker_user_id = $1 AND blocked_user_id = $2`, blockerID, blockedID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotBlocked
	}
	return nil
}

func (r *PGRepository) ListBlocks(ctx context.Context, blockerID string, limit, offset int) ([]BlockedUser, error) {
	rows, err := r.db.Query(ctx, `
		SELECT b.blocked_user_id, COALESCE(p.first_name, ''),
		       COALESCE((SELECT ph.id::text FROM photos ph WHERE ph.user_id = b.blocked_user_id ORDER BY ph.position LIMIT 1), ''),
		       b.created_at
		FROM blocks b
		LEFT JOIN profiles p ON p.user_id = b.blocked_user_id
		WHERE b.blocker_user_id = $1
		ORDER BY b.created_at DESC
		LIMIT $2 OFFSET $3
	`, blockerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]BlockedUser, 0, limit)
	for rows.Next() {
		var b BlockedUser
		if err := rows.Scan(&b.UserID, &b.FirstName, &b.PhotoID, &b.BlockedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *PGRepository) CreateReport(ctx context.Context, reporterID, reportedID, reason, details string) (string, error) {
	var id string
	err := r.db.QueryRow(ctx, `
		INSERT INTO reports (reporter_user_id, reported_user_id, reason, details)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, reporterID, reportedID, reason, details).Scan(&id)
	return id, err
}
