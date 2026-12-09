package notifications

import (
	"context"
	"errors"

	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrRepositoryNotFound = errors.New("notification not found")

type Repository interface {
	CreateMatch(ctx context.Context, userID, actorID, conversationID, body string) (Notification, error)
	UpsertMessage(ctx context.Context, userID, actorID, conversationID, body string) (Notification, error)
	List(ctx context.Context, userID string, before *httpx.Cursor, limit int) ([]Notification, error)
	UnreadCount(ctx context.Context, userID string) (int, error)
	MarkRead(ctx context.Context, userID, id string) error
	MarkAllRead(ctx context.Context, userID string) error
	MarkConversationRead(ctx context.Context, userID, conversationID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

const returningCols = `id, type, body, is_read, created_at, read_at, conversation_id, actor_user_id`

func scanNotification(row pgx.Row, n *Notification, actorID **string) error {
	return row.Scan(&n.ID, &n.Type, &n.Body, &n.IsRead, &n.CreatedAt, &n.ReadAt, &n.ConversationID, actorID)
}

func (r *PGRepository) CreateMatch(ctx context.Context, userID, actorID, conversationID, body string) (Notification, error) {
	var n Notification
	var actor *string
	err := scanNotification(r.db.QueryRow(ctx, `
		INSERT INTO notifications (user_id, type, actor_user_id, conversation_id, body)
		VALUES ($1, 'match', $2, $3, $4)
		RETURNING `+returningCols, userID, actorID, conversationID, body), &n, &actor)
	if actor != nil {
		n.Actor = &Actor{UserID: *actor}
	}
	return n, err
}

func (r *PGRepository) UpsertMessage(ctx context.Context, userID, actorID, conversationID, body string) (Notification, error) {
	var n Notification
	var actor *string
	err := scanNotification(r.db.QueryRow(ctx, `
		INSERT INTO notifications (user_id, type, actor_user_id, conversation_id, body)
		VALUES ($1, 'message', $2, $3, $4)
		ON CONFLICT (user_id, conversation_id) WHERE type = 'message' AND is_read = FALSE
		DO UPDATE SET body = EXCLUDED.body, created_at = NOW()
		RETURNING `+returningCols, userID, actorID, conversationID, body), &n, &actor)
	if actor != nil {
		n.Actor = &Actor{UserID: *actor}
	}
	return n, err
}

func (r *PGRepository) List(ctx context.Context, userID string, before *httpx.Cursor, limit int) ([]Notification, error) {
	args := []any{userID, limit}
	cursorFilter := ""
	if before != nil {
		cursorFilter = `AND (n.created_at, n.id) < ($3, $4::uuid)`
		args = append(args, before.CreatedAt, before.ID)
	}
	rows, err := r.db.Query(ctx, `
		SELECT n.id, n.type, n.body, n.is_read, n.created_at, n.read_at, n.conversation_id,
		       n.actor_user_id, COALESCE(p.first_name, '')
		FROM notifications n
		LEFT JOIN profiles p ON p.user_id = n.actor_user_id
		WHERE n.user_id = $1 `+cursorFilter+`
		ORDER BY n.created_at DESC, n.id DESC
		LIMIT $2
	`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Notification, error) {
		var n Notification
		var actorID *string
		var actorName string
		if err := row.Scan(&n.ID, &n.Type, &n.Body, &n.IsRead, &n.CreatedAt, &n.ReadAt, &n.ConversationID, &actorID, &actorName); err != nil {
			return n, err
		}
		if actorID != nil {
			n.Actor = &Actor{UserID: *actorID, FirstName: actorName}
		}
		return n, nil
	})
}

func (r *PGRepository) UnreadCount(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = FALSE`, userID).Scan(&n)
	return n, err
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, id string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE notifications SET is_read = TRUE, read_at = COALESCE(read_at, NOW())
		WHERE id = $1 AND user_id = $2
	`, id, userID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrRepositoryNotFound
	}
	return err
}

func (r *PGRepository) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE notifications SET is_read = TRUE, read_at = NOW() WHERE user_id = $1 AND is_read = FALSE
	`, userID)
	return err
}

func (r *PGRepository) MarkConversationRead(ctx context.Context, userID, conversationID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE notifications SET is_read = TRUE, read_at = NOW()
		WHERE user_id = $1 AND conversation_id = $2 AND is_read = FALSE
	`, userID, conversationID)
	return err
}
