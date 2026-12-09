package chat

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrRepositoryNotFound = errors.New("conversation not found")

type Repository interface {
	ListConversations(ctx context.Context, userID string, limit, offset int) ([]conversationRow, error)
	GetConversation(ctx context.Context, userID, conversationID string) (conversationRow, error)
	Membership(ctx context.Context, userID, conversationID string) (membership, error)
	ListMessages(ctx context.Context, conversationID string, clearedAt *time.Time, before *httpx.Cursor, limit int) ([]Message, error)
	InsertMessage(ctx context.Context, conversationID, senderID, body string) (Message, error)
	MarkRead(ctx context.Context, userID, conversationID string) (time.Time, error)
	Hide(ctx context.Context, userID, conversationID string) error
	FirstName(ctx context.Context, userID string) (string, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// conversationSelect lists the conversations of $1 (the requester). Every
// query is anchored on the requester's participant row: a conversation the
// user is not part of can never be returned.
const conversationSelect = `
	SELECT c.id, c.match_id, m.created_at,
	       other.user_id, op.first_name, op.birthdate, u.is_demo,
	       lm.id, lm.sender_id, lm.body, lm.created_at,
	       (SELECT COUNT(*) FROM messages mm
	         WHERE mm.conversation_id = c.id
	           AND mm.sender_id <> $1
	           AND mm.created_at > COALESCE(me.last_read_at, '-infinity')
	           AND mm.created_at > COALESCE(me.cleared_at, '-infinity'))::int,
	       other.last_read_at
	FROM conversation_participants me
	JOIN conversations c ON c.id = me.conversation_id
	JOIN matches m ON m.id = c.match_id
	JOIN conversation_participants other ON other.conversation_id = c.id AND other.user_id <> me.user_id
	JOIN profiles op ON op.user_id = other.user_id
	JOIN users u ON u.id = other.user_id
	LEFT JOIN LATERAL (
		SELECT id, sender_id, body, created_at FROM messages
		WHERE conversation_id = c.id AND created_at > COALESCE(me.cleared_at, '-infinity')
		ORDER BY created_at DESC, id DESC
		LIMIT 1
	) lm ON TRUE
	WHERE me.user_id = $1`

func scanConversation(row pgx.Row) (conversationRow, error) {
	var r conversationRow
	var lmID, lmSender, lmBody *string
	var lmAt *time.Time
	err := row.Scan(&r.ID, &r.MatchID, &r.MatchedAt,
		&r.Other.UserID, &r.Other.FirstName, &r.OtherBirthdate, &r.Other.IsDemo,
		&lmID, &lmSender, &lmBody, &lmAt, &r.UnreadCount, &r.OtherLastReadAt)
	if err != nil {
		return r, err
	}
	if lmID != nil {
		r.LastMessage = &Message{ID: *lmID, ConversationID: r.ID, SenderID: *lmSender, Body: *lmBody, CreatedAt: *lmAt}
	}
	return r, nil
}

func (r *PGRepository) ListConversations(ctx context.Context, userID string, limit, offset int) ([]conversationRow, error) {
	rows, err := r.db.Query(ctx, conversationSelect+`
		  AND (me.cleared_at IS NULL OR c.last_message_at > me.cleared_at)
		ORDER BY COALESCE(c.last_message_at, c.created_at) DESC, c.id DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (conversationRow, error) {
		return scanConversation(row)
	})
}

func (r *PGRepository) GetConversation(ctx context.Context, userID, conversationID string) (conversationRow, error) {
	row, err := scanConversation(r.db.QueryRow(ctx, conversationSelect+` AND c.id = $2`, userID, conversationID))
	if errors.Is(err, pgx.ErrNoRows) {
		return conversationRow{}, ErrRepositoryNotFound
	}
	return row, err
}

func (r *PGRepository) Membership(ctx context.Context, userID, conversationID string) (membership, error) {
	var m membership
	err := r.db.QueryRow(ctx, `
		SELECT other.user_id, me.cleared_at, other.last_read_at
		FROM conversation_participants me
		JOIN conversation_participants other ON other.conversation_id = me.conversation_id AND other.user_id <> me.user_id
		WHERE me.conversation_id = $2 AND me.user_id = $1
		  AND NOT EXISTS (
		    SELECT 1 FROM blocks b
		    WHERE (b.blocker_id = me.user_id AND b.blocked_id = other.user_id)
		       OR (b.blocker_id = other.user_id AND b.blocked_id = me.user_id)
		  )
	`, userID, conversationID).Scan(&m.OtherUserID, &m.ClearedAt, &m.OtherReadAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return membership{}, ErrRepositoryNotFound
	}
	return m, err
}

// ListMessages returns the most recent messages older than the cursor, in
// chronological order.
func (r *PGRepository) ListMessages(ctx context.Context, conversationID string, clearedAt *time.Time, before *httpx.Cursor, limit int) ([]Message, error) {
	args := []any{conversationID, clearedAt, limit}
	cursorFilter := ""
	if before != nil {
		cursorFilter = ` AND (created_at, id) < ($4, $5::uuid)`
		args = append(args, before.CreatedAt, before.ID)
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, conversation_id, sender_id, body, created_at FROM (
			SELECT id, conversation_id, sender_id, body, created_at FROM messages
			WHERE conversation_id = $1
			  AND created_at > COALESCE($2::timestamptz, '-infinity')`+cursorFilter+`
			ORDER BY created_at DESC, id DESC
			LIMIT $3
		) recent
		ORDER BY created_at ASC, id ASC
	`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Message, error) {
		var m Message
		return m, row.Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.CreatedAt)
	})
}

func (r *PGRepository) InsertMessage(ctx context.Context, conversationID, senderID, body string) (Message, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Message{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var m Message
	if err := tx.QueryRow(ctx, `
		INSERT INTO messages (conversation_id, sender_id, body) VALUES ($1, $2, $3)
		RETURNING id, conversation_id, sender_id, body, created_at
	`, conversationID, senderID, body).Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.CreatedAt); err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE conversations SET last_message_at = $2 WHERE id = $1`, conversationID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE conversation_participants SET last_read_at = $3 WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, senderID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	return m, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, conversationID string) (time.Time, error) {
	var at time.Time
	err := r.db.QueryRow(ctx, `
		UPDATE conversation_participants
		SET last_read_at = GREATEST(COALESCE(last_read_at, '-infinity'), NOW())
		WHERE conversation_id = $2 AND user_id = $1
		RETURNING last_read_at
	`, userID, conversationID).Scan(&at)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, ErrRepositoryNotFound
	}
	return at, err
}

func (r *PGRepository) Hide(ctx context.Context, userID, conversationID string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE conversation_participants SET cleared_at = NOW(), last_read_at = NOW()
		WHERE conversation_id = $2 AND user_id = $1
	`, userID, conversationID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrRepositoryNotFound
	}
	return err
}

func (r *PGRepository) FirstName(ctx context.Context, userID string) (string, error) {
	var name string
	err := r.db.QueryRow(ctx, `SELECT first_name FROM profiles WHERE user_id = $1`, userID).Scan(&name)
	return name, err
}
