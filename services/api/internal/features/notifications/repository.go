package notifications

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotificationNotFound = errors.New("notification not found")

// Querier is satisfied by *pgxpool.Pool and pgx.Tx so other features can
// create notifications inside their own transactions.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

const columns = `id, user_id, type, title, body, data, is_read, created_at`

func scan(row pgx.Row) (Notification, error) {
	var n Notification
	err := row.Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Body, &n.Data, &n.IsRead, &n.CreatedAt)
	return n, err
}

// Insert creates a notification using q (pool or transaction).
func Insert(ctx context.Context, q Querier, n New) (Notification, error) {
	return scan(q.QueryRow(ctx, `
		INSERT INTO notifications (user_id, type, title, body, data)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+columns, n.UserID, n.Type, n.Title, n.Body, n.Data))
}

// InsertMessageIfNoneUnread creates a "new message" notification unless the
// user already has an unread one for the same match (avoids one notification
// per message). It returns ok=false when nothing was created.
func InsertMessageIfNoneUnread(ctx context.Context, q Querier, n New) (Notification, bool, error) {
	created, err := scan(q.QueryRow(ctx, `
		INSERT INTO notifications (user_id, type, title, body, data)
		SELECT $1, $2, $3, $4, $5
		WHERE NOT EXISTS (
			SELECT 1 FROM notifications
			WHERE user_id = $1 AND type = $2 AND NOT is_read AND data->>'matchId' = $6
		)
		RETURNING `+columns, n.UserID, n.Type, n.Title, n.Body, n.Data, n.Data.MatchID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Notification{}, false, nil
	}
	return created, err == nil, err
}

// MarkMatchRead marks the notifications related to a match as read (used when
// the user opens the conversation).
func MarkMatchRead(ctx context.Context, q Querier, userID, matchID string) error {
	_, err := q.Exec(ctx, `
		UPDATE notifications SET is_read = TRUE, read_at = NOW()
		WHERE user_id = $1 AND NOT is_read AND data->>'matchId' = $2
	`, userID, matchID)
	return err
}

type Repository interface {
	List(ctx context.Context, userID string, limit, offset int) ([]Notification, int, error)
	MarkRead(ctx context.Context, userID, notificationID string) (Notification, error)
	MarkAllRead(ctx context.Context, userID string) error
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

func (r *PGRepository) List(ctx context.Context, userID string, limit, offset int) ([]Notification, int, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT `+columns+` FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Notification, error) { return scan(row) })
	if err != nil {
		return nil, 0, err
	}
	var unread int
	if err := r.dbPool.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND NOT is_read`, userID).Scan(&unread); err != nil {
		return nil, 0, err
	}
	return list, unread, nil
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, notificationID string) (Notification, error) {
	n, err := scan(r.dbPool.QueryRow(ctx, `
		UPDATE notifications
		SET is_read = TRUE, read_at = COALESCE(read_at, NOW())
		WHERE id = $1 AND user_id = $2
		RETURNING `+columns, notificationID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Notification{}, ErrNotificationNotFound
	}
	return n, err
}

func (r *PGRepository) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.dbPool.Exec(ctx, `
		UPDATE notifications SET is_read = TRUE, read_at = NOW() WHERE user_id = $1 AND NOT is_read
	`, userID)
	return err
}
