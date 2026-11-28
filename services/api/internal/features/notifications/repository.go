package notifications

import (
	"context"
	"errors"

	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotificationNotFound = errors.New("notification not found")

type Repository interface {
	CreateMatch(ctx context.Context, userID, actorID, conversationID, title, body string) (Notification, error)
	UpsertMessage(ctx context.Context, userID, senderID, conversationID, preview string) (Notification, error)
	List(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) ([]Notification, error)
	UnreadCount(ctx context.Context, userID string) (int, error)
	MarkRead(ctx context.Context, userID, notificationID string) (Notification, error)
	MarkAllRead(ctx context.Context, userID string) error
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

const returning = `RETURNING id, type, title, body, conversation_id, actor_id, read_at IS NOT NULL, read_at, created_at`

func scan(row pgx.CollectableRow) (Notification, error) {
	var n Notification
	err := row.Scan(&n.ID, &n.Type, &n.Title, &n.Body, &n.ConversationID, &n.ActorID, &n.IsRead, &n.ReadAt, &n.CreatedAt)
	return n, err
}

func one(rows pgx.Rows, err error) (Notification, error) {
	if err != nil {
		return Notification{}, err
	}
	n, err := pgx.CollectExactlyOneRow(rows, scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return Notification{}, ErrNotificationNotFound
	}
	return n, err
}

func (r *PGRepository) CreateMatch(ctx context.Context, userID, actorID, conversationID, title, body string) (Notification, error) {
	return one(r.dbPool.Query(ctx, `
		INSERT INTO notifications (user_id, type, title, body, actor_id, conversation_id)
		VALUES ($1, 'match', $2, $3, $4, $5) `+returning,
		userID, title, body, actorID, conversationID))
}

// UpsertMessage keeps a single unread notification per conversation: new
// messages refresh its preview and timestamp instead of adding rows.
func (r *PGRepository) UpsertMessage(ctx context.Context, userID, senderID, conversationID, preview string) (Notification, error) {
	return one(r.dbPool.Query(ctx, `
		INSERT INTO notifications (user_id, type, title, body, actor_id, conversation_id)
		SELECT $1, 'message', 'Nouveau message de ' || p.first_name, $3, $2, $4
		FROM profiles p WHERE p.user_id = $2
		ON CONFLICT (user_id, conversation_id) WHERE type = 'message' AND read_at IS NULL
		DO UPDATE SET body = EXCLUDED.body, created_at = NOW() `+returning,
		userID, senderID, preview, conversationID))
}

func (r *PGRepository) List(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) ([]Notification, error) {
	var at, id any
	if cursor != nil {
		at, id = cursor.At, cursor.ID
	}
	rows, err := r.dbPool.Query(ctx, `
		SELECT id, type, title, body, conversation_id, actor_id, read_at IS NOT NULL, read_at, created_at
		FROM notifications
		WHERE user_id = $1 AND ($2::timestamptz IS NULL OR (created_at, id) < ($2::timestamptz, $3::uuid))
		ORDER BY created_at DESC, id DESC
		LIMIT $4
	`, userID, at, id, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

func (r *PGRepository) UnreadCount(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.dbPool.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL`, userID).Scan(&n)
	return n, err
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, notificationID string) (Notification, error) {
	return one(r.dbPool.Query(ctx, `
		UPDATE notifications SET read_at = COALESCE(read_at, NOW())
		WHERE id = $1 AND user_id = $2 `+returning, notificationID, userID))
}

func (r *PGRepository) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.dbPool.Exec(ctx, `UPDATE notifications SET read_at = NOW() WHERE user_id = $1 AND read_at IS NULL`, userID)
	return err
}
