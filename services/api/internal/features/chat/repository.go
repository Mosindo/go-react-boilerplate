package chat

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRepoNoAccess      = errors.New("conversation not accessible")
	ErrRepoCursorInvalid = errors.New("invalid cursor")
)

type Repository interface {
	Access(ctx context.Context, conversationID, userID string) (access, error)
	ListMessages(ctx context.Context, conversationID, beforeID string, limit int) ([]Message, error)
	OtherLastReadAt(ctx context.Context, conversationID, otherUserID string) (*time.Time, error)
	CreateMessage(ctx context.Context, conversationID, senderID, recipientID, content string) (Message, error)
	MarkRead(ctx context.Context, conversationID, userID string) (time.Time, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// Access grants entry only to a participant of a conversation backed by an
// active match, with no block in either direction. This is the single
// authorisation gate of every chat endpoint.
func (r *PGRepository) Access(ctx context.Context, conversationID, userID string) (access, error) {
	var a access
	err := r.db.QueryRow(ctx, `
		SELECT CASE WHEN m.user_low_id = $2 THEN m.user_high_id ELSE m.user_low_id END
		FROM matches m
		JOIN conversation_participants cp ON cp.conversation_id = m.conversation_id AND cp.user_id = $2
		WHERE m.conversation_id = $1
		  AND (m.user_low_id = $2 OR m.user_high_id = $2)
		  AND NOT EXISTS (
		    SELECT 1 FROM blocks b
		    WHERE (b.blocker_id = m.user_low_id AND b.blocked_id = m.user_high_id)
		       OR (b.blocker_id = m.user_high_id AND b.blocked_id = m.user_low_id)
		  )
	`, conversationID, userID).Scan(&a.OtherUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return access{}, ErrRepoNoAccess
	}
	return a, err
}

// ListMessages returns up to `limit` messages older than beforeID (or the
// newest ones), in chronological order. Keyset pagination keeps it O(limit).
func (r *PGRepository) ListMessages(ctx context.Context, conversationID, beforeID string, limit int) ([]Message, error) {
	var rows pgx.Rows
	var err error
	if beforeID == "" {
		rows, err = r.db.Query(ctx, `
			SELECT id, conversation_id, sender_user_id, content, created_at
			FROM messages
			WHERE conversation_id = $1
			ORDER BY created_at DESC, id DESC
			LIMIT $2
		`, conversationID, limit)
	} else {
		var exists bool
		if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM messages WHERE id = $1 AND conversation_id = $2)`, beforeID, conversationID).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrRepoCursorInvalid
		}
		rows, err = r.db.Query(ctx, `
			SELECT m.id, m.conversation_id, m.sender_user_id, m.content, m.created_at
			FROM messages m, (SELECT created_at, id FROM messages WHERE id = $2) cur
			WHERE m.conversation_id = $1
			  AND (m.created_at, m.id) < (cur.created_at, cur.id)
			ORDER BY m.created_at DESC, m.id DESC
			LIMIT $3
		`, conversationID, beforeID, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Message, 0, limit)
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.SenderUserID, &m.Content, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

func (r *PGRepository) OtherLastReadAt(ctx context.Context, conversationID, otherUserID string) (*time.Time, error) {
	var t *time.Time
	err := r.db.QueryRow(ctx, `
		SELECT last_read_at FROM conversation_participants
		WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, otherUserID).Scan(&t)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return t, err
}

func (r *PGRepository) CreateMessage(ctx context.Context, conversationID, senderID, recipientID, content string) (Message, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Message{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var m Message
	if err := tx.QueryRow(ctx, `
		INSERT INTO messages (conversation_id, sender_user_id, recipient_user_id, content)
		VALUES ($1, $2, $3, $4)
		RETURNING id, conversation_id, sender_user_id, content, created_at
	`, conversationID, senderID, recipientID, content).Scan(&m.ID, &m.ConversationID, &m.SenderUserID, &m.Content, &m.CreatedAt); err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE conversations SET updated_at = $2 WHERE id = $1`, conversationID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	// Sending implies having read the conversation up to this message.
	if _, err := tx.Exec(ctx, `
		UPDATE conversation_participants SET last_read_at = $3
		WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, senderID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	return m, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, conversationID, userID string) (time.Time, error) {
	var t time.Time
	err := r.db.QueryRow(ctx, `
		UPDATE conversation_participants
		SET last_read_at = GREATEST(COALESCE(last_read_at, '-infinity'::timestamptz), NOW())
		WHERE conversation_id = $1 AND user_id = $2
		RETURNING last_read_at
	`, conversationID, userID).Scan(&t)
	return t, err
}
