package notifications

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("notification not found")

// Execer is satisfied by *pgxpool.Pool and pgx.Tx.
type Execer interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Insert creates a notification. Other features call it inside their own
// transaction so notifications are consistent with the event they describe.
func Insert(ctx context.Context, q Execer, n New) (Notification, error) {
	data := n.Data
	if data == nil {
		data = map[string]string{}
	}
	out := Notification{Type: n.Type, Title: n.Title, Body: n.Body, Data: data, UserID: n.UserID}
	err := q.QueryRow(ctx, `
		INSERT INTO notifications (user_id, type, title, body, data)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`, n.UserID, n.Type, n.Title, n.Body, data).Scan(&out.ID, &out.CreatedAt)
	return out, err
}

// DeleteForConversation removes notifications pointing at a conversation that
// no longer exists (unmatch, block).
func DeleteForConversation(ctx context.Context, q Execer, conversationID string) error {
	_, err := q.Exec(ctx, `DELETE FROM notifications WHERE data->>'conversationId' = $1`, conversationID)
	return err
}

type Repository interface {
	List(ctx context.Context, userID string, limit int, cursor *httpx.Cursor) ([]Notification, error)
	UnreadCount(ctx context.Context, userID string) (int, error)
	MarkRead(ctx context.Context, userID, id string) error
	MarkAllRead(ctx context.Context, userID string) error
	Badges(ctx context.Context, userID string) (Badges, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) List(ctx context.Context, userID string, limit int, cursor *httpx.Cursor) ([]Notification, error) {
	var curTime *time.Time
	var curID *string
	if cursor != nil {
		curTime, curID = &cursor.Time, &cursor.ID
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, type, title, body, data, read_at IS NOT NULL, created_at
		FROM notifications
		WHERE user_id = $1
		  AND ($2::timestamptz IS NULL OR (created_at, id) < ($2, $3::uuid))
		ORDER BY created_at DESC, id DESC
		LIMIT $4
	`, userID, curTime, curID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Notification, error) {
		var n Notification
		err := row.Scan(&n.ID, &n.Type, &n.Title, &n.Body, &n.Data, &n.IsRead, &n.CreatedAt)
		if n.Data == nil {
			n.Data = map[string]string{}
		}
		return n, err
	})
}

func (r *PGRepository) UnreadCount(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL`, userID).Scan(&n)
	return n, err
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, id string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE notifications SET read_at = COALESCE(read_at, NOW()) WHERE id = $1 AND user_id = $2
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
	_, err := r.db.Exec(ctx, `UPDATE notifications SET read_at = NOW() WHERE user_id = $1 AND read_at IS NULL`, userID)
	return err
}

// Badges aggregates the counters shown on navigation tabs in one round trip.
func (r *PGRepository) Badges(ctx context.Context, userID string) (Badges, error) {
	var b Badges
	err := r.db.QueryRow(ctx, `
		SELECT
		  (SELECT COUNT(*)
		     FROM conversation_participants cp
		     JOIN messages m ON m.conversation_id = cp.conversation_id
		    WHERE cp.user_id = $1
		      AND m.sender_id <> $1
		      AND m.created_at > COALESCE(cp.last_read_at, '-infinity')
		      AND m.created_at > COALESCE(cp.hidden_at, '-infinity')),
		  (SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL),
		  (SELECT COUNT(*)
		     FROM swipes s
		     JOIN profiles p ON p.user_id = s.swiper_id AND p.is_visible AND NOT p.under_review
		    WHERE s.target_id = $1 AND s.action = 'like'
		      AND NOT EXISTS (SELECT 1 FROM swipes mine WHERE mine.swiper_id = $1 AND mine.target_id = s.swiper_id)
		      AND NOT EXISTS (SELECT 1 FROM blocks b WHERE (b.blocker_id = $1 AND b.blocked_id = s.swiper_id)
		                                              OR (b.blocker_id = s.swiper_id AND b.blocked_id = $1)))
	`, userID).Scan(&b.UnreadMessages, &b.UnreadNotifications, &b.LikesReceived)
	return b, err
}
