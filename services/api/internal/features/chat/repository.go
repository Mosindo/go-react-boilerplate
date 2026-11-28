package chat

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrConversationNotFound = errors.New("conversation not found")

type Repository interface {
	GetMembership(ctx context.Context, conversationID, userID string) (Membership, error)
	ListMessages(ctx context.Context, conversationID string, before *httpx.Cursor, limit int) ([]Message, error)
	CreateMessage(ctx context.Context, conversationID, senderID, body string, clientID *string) (Message, bool, error)
	MarkRead(ctx context.Context, conversationID, userID string) (time.Time, error)
	Hide(ctx context.Context, conversationID, userID string) error
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

// GetMembership returns the conversation only if userID participates in it
// and no block exists between the two participants. Any other case is
// reported as "not found" so conversation ids cannot be probed.
func (r *PGRepository) GetMembership(ctx context.Context, conversationID, userID string) (Membership, error) {
	var m Membership
	err := r.dbPool.QueryRow(ctx, `
		SELECT c.id, c.match_id, other.user_id, op.first_name, other.last_read_at
		FROM conversations c
		JOIN conversation_participants me ON me.conversation_id = c.id AND me.user_id = $2
		JOIN conversation_participants other ON other.conversation_id = c.id AND other.user_id <> $2
		JOIN profiles op ON op.user_id = other.user_id
		WHERE c.id = $1
		  AND NOT EXISTS (
		    SELECT 1 FROM blocks b
		    WHERE (b.blocker_id = $2 AND b.blocked_id = other.user_id) OR (b.blocker_id = other.user_id AND b.blocked_id = $2)
		  )
	`, conversationID, userID).Scan(&m.ConversationID, &m.MatchID, &m.OtherUserID, &m.OtherFirstName, &m.OtherLastReadAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Membership{}, ErrConversationNotFound
		}
		return Membership{}, err
	}
	return m, nil
}

func scanMessage(row pgx.CollectableRow) (Message, error) {
	var m Message
	err := row.Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.ClientID, &m.CreatedAt)
	return m, err
}

// ListMessages returns messages newest first, before the cursor.
func (r *PGRepository) ListMessages(ctx context.Context, conversationID string, before *httpx.Cursor, limit int) ([]Message, error) {
	var at, id any
	if before != nil {
		at, id = before.At, before.ID
	}
	rows, err := r.dbPool.Query(ctx, `
		SELECT id, conversation_id, sender_id, body, client_id, created_at
		FROM messages
		WHERE conversation_id = $1
		  AND ($2::timestamptz IS NULL OR (created_at, id) < ($2::timestamptz, $3::uuid))
		ORDER BY created_at DESC, id DESC
		LIMIT $4
	`, conversationID, at, id, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanMessage)
}

// CreateMessage inserts a message. When the client supplies a clientId the
// call is idempotent: retrying returns the original message (created=false).
func (r *PGRepository) CreateMessage(ctx context.Context, conversationID, senderID, body string, clientID *string) (Message, bool, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return Message{}, false, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		INSERT INTO messages (conversation_id, sender_id, body, client_id)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (conversation_id, sender_id, client_id) WHERE client_id IS NOT NULL DO NOTHING
		RETURNING id, conversation_id, sender_id, body, client_id, created_at
	`, conversationID, senderID, body, clientID)
	if err != nil {
		return Message{}, false, err
	}
	inserted, err := pgx.CollectRows(rows, scanMessage)
	if err != nil {
		return Message{}, false, err
	}
	if len(inserted) == 0 {
		rows, err := tx.Query(ctx, `
			SELECT id, conversation_id, sender_id, body, client_id, created_at
			FROM messages WHERE conversation_id = $1 AND sender_id = $2 AND client_id = $3
		`, conversationID, senderID, clientID)
		if err != nil {
			return Message{}, false, err
		}
		existing, err := pgx.CollectExactlyOneRow(rows, scanMessage)
		if err != nil {
			return Message{}, false, err
		}
		return existing, false, tx.Commit(ctx)
	}
	msg := inserted[0]
	if _, err := tx.Exec(ctx, `UPDATE conversations SET last_message_at = GREATEST(COALESCE(last_message_at, $2), $2) WHERE id = $1`, conversationID, msg.CreatedAt); err != nil {
		return Message{}, false, err
	}
	// Sending implies having read everything before.
	if _, err := tx.Exec(ctx, `
		UPDATE conversation_participants SET last_read_at = $3
		WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, senderID, msg.CreatedAt); err != nil {
		return Message{}, false, err
	}
	return msg, true, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, conversationID, userID string) (time.Time, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return time.Time{}, err
	}
	defer tx.Rollback(ctx)
	var readAt time.Time
	err = tx.QueryRow(ctx, `
		UPDATE conversation_participants
		SET last_read_at = GREATEST(COALESCE(last_read_at, '-infinity'::timestamptz), NOW())
		WHERE conversation_id = $1 AND user_id = $2
		RETURNING last_read_at
	`, conversationID, userID).Scan(&readAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return time.Time{}, ErrConversationNotFound
		}
		return time.Time{}, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE notifications SET read_at = NOW()
		WHERE user_id = $1 AND conversation_id = $2 AND read_at IS NULL
	`, userID, conversationID); err != nil {
		return time.Time{}, err
	}
	return readAt, tx.Commit(ctx)
}

func (r *PGRepository) Hide(ctx context.Context, conversationID, userID string) error {
	tag, err := r.dbPool.Exec(ctx, `
		UPDATE conversation_participants SET hidden_at = NOW(), last_read_at = NOW()
		WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrConversationNotFound
	}
	return nil
}
