package notifications

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotificationNotFound = errors.New("notification not found")

type Repository interface {
	List(ctx context.Context, userID string, limit, offset int) ([]Notification, error)
	Create(ctx context.Context, userID, kind, title, body string, matchID *string) (Notification, error)
	// UpsertUnreadMessage keeps a single unread "message" notification per conversation.
	UpsertUnreadMessage(ctx context.Context, userID, matchID, title, body string) (Notification, error)
	MarkRead(ctx context.Context, userID, notificationID string) (Notification, error)
	MarkAllRead(ctx context.Context, userID string) error
	MarkMatchMessagesRead(ctx context.Context, userID, matchID string) error
	Badges(ctx context.Context, userID string) (Badges, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

const columns = `id, type, title, body, match_id, is_read, created_at, read_at`

func scan(row pgx.Row) (Notification, error) {
	var n Notification
	err := row.Scan(&n.ID, &n.Type, &n.Title, &n.Body, &n.MatchID, &n.IsRead, &n.CreatedAt, &n.ReadAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Notification{}, ErrNotificationNotFound
	}
	return n, err
}

func (r *PGRepository) List(ctx context.Context, userID string, limit, offset int) ([]Notification, error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+columns+` FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Notification, error) { return scan(row) })
}

func (r *PGRepository) Create(ctx context.Context, userID, kind, title, body string, matchID *string) (Notification, error) {
	return scan(r.db.QueryRow(ctx, `
		INSERT INTO notifications (user_id, type, title, body, match_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+columns, userID, kind, title, body, matchID))
}

func (r *PGRepository) UpsertUnreadMessage(ctx context.Context, userID, matchID, title, body string) (Notification, error) {
	return scan(r.db.QueryRow(ctx, `
		INSERT INTO notifications (user_id, type, title, body, match_id)
		VALUES ($1, 'message', $2, $3, $4)
		ON CONFLICT (user_id, match_id) WHERE type = 'message' AND NOT is_read
		DO UPDATE SET title = EXCLUDED.title, body = EXCLUDED.body, created_at = NOW()
		RETURNING `+columns, userID, title, body, matchID))
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, notificationID string) (Notification, error) {
	return scan(r.db.QueryRow(ctx, `
		UPDATE notifications SET is_read = TRUE, read_at = COALESCE(read_at, NOW())
		WHERE id = $1 AND user_id = $2
		RETURNING `+columns, notificationID, userID))
}

func (r *PGRepository) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `UPDATE notifications SET is_read = TRUE, read_at = NOW() WHERE user_id = $1 AND NOT is_read`, userID)
	return err
}

func (r *PGRepository) MarkMatchMessagesRead(ctx context.Context, userID, matchID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE notifications SET is_read = TRUE, read_at = NOW()
		WHERE user_id = $1 AND match_id = $2 AND type = 'message' AND NOT is_read
	`, userID, matchID)
	return err
}

func (r *PGRepository) Badges(ctx context.Context, userID string) (Badges, error) {
	var b Badges
	err := r.db.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM notifications WHERE user_id = $1 AND NOT is_read),
			(SELECT count(*)
			 FROM conversation_participants cp
			 JOIN matches m ON m.id = cp.conversation_id AND m.ended_at IS NULL
			 WHERE cp.user_id = $1
			   AND EXISTS (
				SELECT 1 FROM messages msg
				WHERE msg.conversation_id = cp.conversation_id
				  AND msg.sender_id <> $1
				  AND msg.created_at > GREATEST(COALESCE(cp.last_read_at, '-infinity'), COALESCE(cp.cleared_at, '-infinity'))
			   ))
	`, userID).Scan(&b.UnreadNotifications, &b.UnreadConversations)
	return b, err
}
