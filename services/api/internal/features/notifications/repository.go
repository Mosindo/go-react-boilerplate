package notifications

import (
	"context"
	"errors"

	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoNotFound = errors.New("notifications: not found")

type Repository interface {
	List(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) ([]Notification, error)
	UnreadCount(ctx context.Context, userID string) (int, error)
	MarkRead(ctx context.Context, userID, id string) error
	MarkAllRead(ctx context.Context, userID string) error
	Create(ctx context.Context, userID, kind, title, body string, data map[string]string) (Notification, error)
	Collapse(ctx context.Context, userID, kind string) (Notification, bool, error)
	DeleteUnread(ctx context.Context, userID, kind string) error
	SavePushToken(ctx context.Context, sessionID, token string) error
	PushTokens(ctx context.Context, userID string) ([]string, error)
	DeletePushTokens(ctx context.Context, tokens []string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

const columns = `id, type, title, body, data, is_read, created_at, read_at`

func scan(row pgx.Row) (Notification, error) {
	var n Notification
	err := row.Scan(&n.ID, &n.Type, &n.Title, &n.Body, &n.Data, &n.IsRead, &n.CreatedAt, &n.ReadAt)
	if n.Data == nil {
		n.Data = map[string]string{}
	}
	return n, err
}

func (r *PGRepository) List(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) ([]Notification, error) {
	var rows pgx.Rows
	var err error
	if cursor == nil {
		rows, err = r.db.Query(ctx, `SELECT `+columns+` FROM notifications
			WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2`, userID, limit)
	} else {
		rows, err = r.db.Query(ctx, `SELECT `+columns+` FROM notifications
			WHERE user_id = $1 AND (created_at, id) < ($2, $3::uuid)
			ORDER BY created_at DESC, id DESC LIMIT $4`, userID, cursor.At, cursor.ID, limit)
	}
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Notification, error) { return scan(row) })
}

func (r *PGRepository) UnreadCount(ctx context.Context, userID string) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE user_id = $1 AND is_read = FALSE`, userID).Scan(&count)
	return count, err
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, id string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE notifications SET is_read = TRUE, read_at = COALESCE(read_at, NOW())
		WHERE id = $1 AND user_id = $2
	`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errRepoNotFound
	}
	return nil
}

func (r *PGRepository) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE notifications SET is_read = TRUE, read_at = NOW() WHERE user_id = $1 AND is_read = FALSE
	`, userID)
	return err
}

func (r *PGRepository) Create(ctx context.Context, userID, kind, title, body string, data map[string]string) (Notification, error) {
	if data == nil {
		data = map[string]string{}
	}
	return scan(r.db.QueryRow(ctx, `
		INSERT INTO notifications (user_id, type, title, body, data)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+columns, userID, kind, title, body, data))
}

// Collapse refreshes the most recent unread notification of the same kind
// instead of creating a new one (used for likes, which can be numerous).
func (r *PGRepository) Collapse(ctx context.Context, userID, kind string) (Notification, bool, error) {
	n, err := scan(r.db.QueryRow(ctx, `
		UPDATE notifications SET created_at = NOW()
		WHERE id = (
			SELECT id FROM notifications
			WHERE user_id = $1 AND type = $2 AND is_read = FALSE
			ORDER BY created_at DESC LIMIT 1
		)
		RETURNING `+columns, userID, kind))
	if errors.Is(err, pgx.ErrNoRows) {
		return Notification{}, false, nil
	}
	if err != nil {
		return Notification{}, false, err
	}
	return n, true, nil
}

// DeleteUnread removes the unread notifications of a kind.
func (r *PGRepository) DeleteUnread(ctx context.Context, userID, kind string) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM notifications WHERE user_id = $1 AND type = $2 AND is_read = FALSE
	`, userID, kind)
	return err
}

// SavePushToken attaches a device to a session. A device that was attached to
// another session (other account, reinstalled app) leaves it.
func (r *PGRepository) SavePushToken(ctx context.Context, sessionID, token string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Serializes registrations of the same device, which would otherwise break
	// the unique index.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, token); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM push_tokens WHERE token = $1 AND session_id <> $2`, token, sessionID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO push_tokens (session_id, token) VALUES ($1, $2)
		ON CONFLICT (session_id) DO UPDATE SET token = EXCLUDED.token, updated_at = NOW()
	`, sessionID, token); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// PushTokens returns the devices of a user that are still signed in.
func (r *PGRepository) PushTokens(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.db.Query(ctx, `
		SELECT pt.token
		FROM sessions s
		JOIN push_tokens pt ON pt.session_id = s.id
		WHERE s.user_id = $1 AND s.revoked_at IS NULL AND s.expires_at > NOW()
	`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (r *PGRepository) DeletePushTokens(ctx context.Context, tokens []string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM push_tokens WHERE token = ANY($1)`, tokens)
	return err
}
