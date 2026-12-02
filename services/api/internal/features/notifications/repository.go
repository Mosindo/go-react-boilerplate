package notifications

import (
	"context"

	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	List(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) ([]Notification, error)
	MarkRead(ctx context.Context, userID, notificationID string) (bool, error)
	MarkAllRead(ctx context.Context, userID string) error
	Badges(ctx context.Context, userID string) (Badges, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) List(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) ([]Notification, error) {
	args := []any{userID, limit}
	clause := ""
	if cursor != nil {
		args = append(args, cursor.At, cursor.ID)
		clause = ` AND (created_at, id) < ($3, $4::uuid)`
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, type, title, body, data, read_at, created_at
		FROM notifications WHERE user_id = $1`+clause+`
		ORDER BY created_at DESC, id DESC
		LIMIT $2
	`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Notification, error) {
		var n Notification
		err := row.Scan(&n.ID, &n.Type, &n.Title, &n.Body, &n.Data, &n.ReadAt, &n.CreatedAt)
		return n, err
	})
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, notificationID string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE notifications SET read_at = COALESCE(read_at, NOW())
		WHERE id = $1 AND user_id = $2
	`, notificationID, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (r *PGRepository) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `UPDATE notifications SET read_at = NOW() WHERE user_id = $1 AND read_at IS NULL`, userID)
	return err
}

func (r *PGRepository) Badges(ctx context.Context, userID string) (Badges, error) {
	var b Badges
	err := r.db.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL)::int,
			(SELECT count(*)
			   FROM conversation_participants me
			   JOIN conversations c ON c.id = me.conversation_id
			   JOIN matches m ON m.id = c.match_id AND m.ended_at IS NULL
			   JOIN messages x ON x.conversation_id = c.id
			  WHERE me.user_id = $1 AND x.sender_user_id <> $1
			    AND x.created_at > COALESCE(me.last_read_at, '-infinity')
			    AND x.created_at > COALESCE(me.hidden_at, '-infinity')
			    AND NOT EXISTS (
			      SELECT 1 FROM blocks b
			      WHERE (b.blocker_user_id = $1 AND b.blocked_user_id = x.sender_user_id)
			         OR (b.blocker_user_id = x.sender_user_id AND b.blocked_user_id = $1)
			    ))::int,
			(SELECT count(*)
			   FROM swipes s
			   JOIN profiles p ON p.user_id = s.from_user_id AND p.is_visible
			  WHERE s.to_user_id = $1 AND s.action = 'like'
			    AND NOT EXISTS (SELECT 1 FROM swipes mine WHERE mine.from_user_id = $1 AND mine.to_user_id = s.from_user_id)
			    AND NOT EXISTS (
			      SELECT 1 FROM blocks b
			      WHERE (b.blocker_user_id = $1 AND b.blocked_user_id = s.from_user_id)
			         OR (b.blocker_user_id = s.from_user_id AND b.blocked_user_id = $1)
			    ))::int
	`, userID).Scan(&b.UnreadNotifications, &b.UnreadMessages, &b.LikesReceived)
	return b, err
}
