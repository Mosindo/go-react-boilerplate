package chat

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrConversationNotFound is returned both when the conversation does not
// exist and when the caller is not a member, so membership cannot be probed.
var ErrConversationNotFound = errors.New("conversation not found")

type Repository interface {
	Access(ctx context.Context, conversationID, userID string) (Access, error)
	ListMessages(ctx context.Context, conversationID string, before *time.Time, limit int) ([]Message, error)
	CreateMessage(ctx context.Context, access Access, senderID, content string) (Message, error)
	MarkRead(ctx context.Context, conversationID, userID string, at time.Time) (time.Time, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

// Access only succeeds for the two members of an active match. Unmatching or
// blocking deletes the conversation, which revokes access immediately.
func (r *PGRepository) Access(ctx context.Context, conversationID, userID string) (Access, error) {
	a := Access{ConversationID: conversationID}
	err := r.dbPool.QueryRow(ctx, `
		SELECT m.id,
		       CASE WHEN m.user_a_id = $2 THEN m.user_b_id ELSE m.user_a_id END,
		       peer.last_read_at,
		       me.last_read_at
		FROM matches m
		JOIN conversation_participants me
		  ON me.conversation_id = m.conversation_id AND me.user_id = $2
		LEFT JOIN conversation_participants peer
		  ON peer.conversation_id = m.conversation_id AND peer.user_id <> $2
		WHERE m.conversation_id = $1
		  AND (m.user_a_id = $2 OR m.user_b_id = $2)
		  AND NOT EXISTS (
		        SELECT 1 FROM blocks b
		         WHERE (b.blocker_user_id = m.user_a_id AND b.blocked_user_id = m.user_b_id)
		            OR (b.blocker_user_id = m.user_b_id AND b.blocked_user_id = m.user_a_id))
	`, conversationID, userID).Scan(&a.MatchID, &a.PeerID, &a.PeerLastReadAt, &a.MyLastReadAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Access{}, ErrConversationNotFound
	}
	return a, err
}

// ListMessages pages backwards from `before` (newest first in SQL) and returns
// the page in chronological order.
func (r *PGRepository) ListMessages(ctx context.Context, conversationID string, before *time.Time, limit int) ([]Message, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT id, conversation_id, sender_user_id, content, created_at
		FROM messages
		WHERE conversation_id = $1
		  AND ($2::timestamptz IS NULL OR created_at < $2)
		ORDER BY created_at DESC, id DESC
		LIMIT $3
	`, conversationID, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Message, 0, limit)
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Content, &m.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}
	return items, nil
}

func (r *PGRepository) CreateMessage(ctx context.Context, access Access, senderID, content string) (Message, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return Message{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var m Message
	err = tx.QueryRow(ctx, `
		INSERT INTO messages (conversation_id, sender_user_id, recipient_user_id, content)
		SELECT $1, $2, $3, $4
		WHERE EXISTS (SELECT 1 FROM conversations WHERE id = $1)
		RETURNING id, conversation_id, sender_user_id, content, created_at
	`, access.ConversationID, senderID, access.PeerID, content).Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Content, &m.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, ErrConversationNotFound
	}
	if err != nil {
		return Message{}, err
	}
	// Sending implies having read everything before.
	if _, err := tx.Exec(ctx, `
		UPDATE conversation_participants SET last_read_at = $3
		WHERE conversation_id = $1 AND user_id = $2
	`, access.ConversationID, senderID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE conversations SET updated_at = NOW() WHERE id = $1`, access.ConversationID); err != nil {
		return Message{}, err
	}
	return m, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, conversationID, userID string, at time.Time) (time.Time, error) {
	var readAt time.Time
	err := r.dbPool.QueryRow(ctx, `
		UPDATE conversation_participants
		SET last_read_at = GREATEST(COALESCE(last_read_at, '-infinity'::timestamptz), $3)
		WHERE conversation_id = $1 AND user_id = $2
		RETURNING last_read_at
	`, conversationID, userID, at).Scan(&readAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, ErrConversationNotFound
	}
	return readAt, err
}
