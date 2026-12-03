package notifications

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("notification not found")

type Repository interface {
	Create(ctx context.Context, userID, kind, title, body string, data []byte) (Notification, error)
	List(ctx context.Context, userID string, before *string, limit int) ([]Notification, error)
	UnreadCount(ctx context.Context, userID string) (int, error)
	HasUnread(ctx context.Context, userID, kind string) (bool, error)
	MarkRead(ctx context.Context, userID, id string) error
	MarkAllRead(ctx context.Context, userID string) error
}

type PGRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) *PGRepository {
	return &PGRepository{pool: pool}
}

const columns = `id, type, title, body, data, is_read, created_at, read_at`

func scan(row pgx.Row) (Notification, error) {
	var n Notification
	var data []byte
	var readAt *time.Time
	if err := row.Scan(&n.ID, &n.Type, &n.Title, &n.Body, &data, &n.IsRead, &n.CreatedAt, &readAt); err != nil {
		return Notification{}, err
	}
	n.Data = data
	n.ReadAt = readAt
	return n, nil
}

func (r *PGRepository) Create(ctx context.Context, userID, kind, title, body string, data []byte) (Notification, error) {
	return scan(r.pool.QueryRow(ctx, `
		INSERT INTO notifications (user_id, type, title, body, data)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+columns, userID, kind, title, body, data))
}

// List uses keyset pagination on (created_at, id) of the cursor row.
func (r *PGRepository) List(ctx context.Context, userID string, before *string, limit int) ([]Notification, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+columns+`
		FROM notifications n
		WHERE n.user_id = $1
		  AND ($2::uuid IS NULL OR (n.created_at, n.id) < (
			SELECT c.created_at, c.id FROM notifications c WHERE c.id = $2 AND c.user_id = $1
		  ))
		ORDER BY n.created_at DESC, n.id DESC
		LIMIT $3
	`, userID, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Notification, 0, limit)
	for rows.Next() {
		n, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (r *PGRepository) UnreadCount(ctx context.Context, userID string) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND NOT is_read`, userID).Scan(&count)
	return count, err
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE notifications SET is_read = TRUE, read_at = COALESCE(read_at, NOW())
		WHERE id = $1 AND user_id = $2
	`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PGRepository) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE notifications SET is_read = TRUE, read_at = NOW()
		WHERE user_id = $1 AND NOT is_read
	`, userID)
	return err
}

func (r *PGRepository) HasUnread(ctx context.Context, userID, kind string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM notifications WHERE user_id = $1 AND type = $2 AND NOT is_read)
	`, userID, kind).Scan(&exists)
	return exists, err
}
