package chat

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotParticipant is returned for unknown conversations AND for conversations
// the caller does not belong to, so existence is never leaked.
var ErrNotParticipant = errors.New("conversation not found")

type Repository interface {
	List(ctx context.Context, userID string, limit, offset int, onlyID string) ([]conversationRow, error)
	Messages(ctx context.Context, userID, conversationID, beforeID string, limit int) ([]Message, *time.Time, error)
	Send(ctx context.Context, userID, conversationID, body string) (Message, string, error)
	MarkRead(ctx context.Context, userID, conversationID string) (time.Time, string, error)
	Hide(ctx context.Context, userID, conversationID string) error
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

// List returns the caller's conversations with last message and unread count in
// a single query (no N+1). A locally deleted conversation reappears only when a
// newer message arrives.
func (r *PGRepository) List(ctx context.Context, userID string, limit, offset int, onlyID string) ([]conversationRow, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT
			c.id, c.match_id, m.created_at, other.user_id, me.last_read_at, other.last_read_at,
			lm.id, lm.sender_id, lm.body, lm.created_at,
			(
				SELECT COUNT(*) FROM messages mu
				WHERE mu.conversation_id = c.id
				  AND mu.sender_id <> $1
				  AND mu.created_at > COALESCE(me.last_read_at, '-infinity')
				  AND mu.created_at > COALESCE(me.hidden_at, '-infinity')
			)
		FROM conversation_participants me
		JOIN conversations c ON c.id = me.conversation_id
		JOIN matches m ON m.id = c.match_id
		JOIN conversation_participants other ON other.conversation_id = c.id AND other.user_id <> $1
		LEFT JOIN LATERAL (
			SELECT id, sender_id, body, created_at
			FROM messages
			WHERE conversation_id = c.id AND created_at > COALESCE(me.hidden_at, '-infinity')
			ORDER BY created_at DESC, id DESC
			LIMIT 1
		) lm ON TRUE
		WHERE me.user_id = $1
		  AND ($4 = '' OR c.id::text = $4)
		  AND (me.hidden_at IS NULL OR c.last_message_at > me.hidden_at OR $4 <> '')
		ORDER BY COALESCE(c.last_message_at, m.created_at) DESC, c.id
		LIMIT $2 OFFSET $3
	`, userID, limit, offset, onlyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]conversationRow, 0, limit)
	for rows.Next() {
		var row conversationRow
		var msgID, senderID, body *string
		var createdAt *time.Time
		var unread int64
		if err := rows.Scan(&row.ID, &row.MatchID, &row.MatchedAt, &row.OtherUserID, &row.MyLastReadAt, &row.OtherLastReadAt,
			&msgID, &senderID, &body, &createdAt, &unread); err != nil {
			return nil, err
		}
		row.UnreadCount = int(unread)
		if msgID != nil {
			row.LastMessage = &Message{ID: *msgID, ConversationID: row.ID, SenderID: *senderID, Body: *body, CreatedAt: *createdAt}
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// Messages returns a page of messages, newest first, older than beforeID.
func (r *PGRepository) Messages(ctx context.Context, userID, conversationID, beforeID string, limit int) ([]Message, *time.Time, error) {
	var hiddenAt, otherLastRead *time.Time
	err := r.dbPool.QueryRow(ctx, `
		SELECT me.hidden_at, other.last_read_at
		FROM conversation_participants me
		JOIN conversation_participants other ON other.conversation_id = me.conversation_id AND other.user_id <> me.user_id
		WHERE me.conversation_id = $1 AND me.user_id = $2
	`, conversationID, userID).Scan(&hiddenAt, &otherLastRead)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, ErrNotParticipant
		}
		return nil, nil, err
	}

	rows, err := r.dbPool.Query(ctx, `
		SELECT m.id, m.conversation_id, m.sender_id, m.body, m.created_at
		FROM messages m
		WHERE m.conversation_id = $1
		  AND m.created_at > COALESCE($2::timestamptz, '-infinity')
		  AND (
			$3 = ''
			OR (m.created_at, m.id) < (
				SELECT b.created_at, b.id FROM messages b WHERE b.id::text = $3 AND b.conversation_id = $1
			)
		  )
		ORDER BY m.created_at DESC, m.id DESC
		LIMIT $4
	`, conversationID, hiddenAt, beforeID, limit)
	if err != nil {
		return nil, nil, err
	}
	messages, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Message, error) {
		var m Message
		err := row.Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.CreatedAt)
		return m, err
	})
	return messages, otherLastRead, err
}

// Send stores a message after verifying membership, and returns the recipient id.
func (r *PGRepository) Send(ctx context.Context, userID, conversationID, body string) (Message, string, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return Message{}, "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var otherID string
	err = tx.QueryRow(ctx, `
		SELECT other.user_id
		FROM conversation_participants me
		JOIN conversation_participants other ON other.conversation_id = me.conversation_id AND other.user_id <> me.user_id
		WHERE me.conversation_id = $1 AND me.user_id = $2
		FOR SHARE OF me
	`, conversationID, userID).Scan(&otherID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Message{}, "", ErrNotParticipant
		}
		return Message{}, "", err
	}

	var m Message
	if err := tx.QueryRow(ctx, `
		INSERT INTO messages (conversation_id, sender_id, body)
		VALUES ($1, $2, $3)
		RETURNING id, conversation_id, sender_id, body, created_at
	`, conversationID, userID, body).Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.CreatedAt); err != nil {
		return Message{}, "", err
	}
	if _, err := tx.Exec(ctx, `UPDATE conversations SET last_message_at = $2 WHERE id = $1`, conversationID, m.CreatedAt); err != nil {
		return Message{}, "", err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE conversation_participants SET last_read_at = $3
		WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, userID, m.CreatedAt); err != nil {
		return Message{}, "", err
	}
	return m, otherID, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, conversationID string) (time.Time, string, error) {
	var readAt time.Time
	var otherID string
	err := r.dbPool.QueryRow(ctx, `
		UPDATE conversation_participants me
		SET last_read_at = clock_timestamp()
		FROM conversation_participants other
		WHERE me.conversation_id = $1 AND me.user_id = $2
		  AND other.conversation_id = me.conversation_id AND other.user_id <> me.user_id
		RETURNING me.last_read_at, other.user_id
	`, conversationID, userID).Scan(&readAt, &otherID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return time.Time{}, "", ErrNotParticipant
		}
		return time.Time{}, "", err
	}
	return readAt, otherID, nil
}

func (r *PGRepository) Hide(ctx context.Context, userID, conversationID string) error {
	tag, err := r.dbPool.Exec(ctx, `
		UPDATE conversation_participants
		SET hidden_at = clock_timestamp(), last_read_at = clock_timestamp()
		WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotParticipant
	}
	return nil
}
