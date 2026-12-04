package chat

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrConversationNotFound = errors.New("conversation not found")
	ErrEmptyMessage         = errors.New("empty message")
	ErrMessageTooLong       = errors.New("message too long")
)

type Repository interface {
	ListConversations(ctx context.Context, userID string, limit int, cursor *httpx.Cursor) ([]Conversation, []string, error)
	GetConversation(ctx context.Context, userID, conversationID string) (Conversation, string, error)
	ListMessages(ctx context.Context, userID, conversationID string, limit int, before *httpx.Cursor) ([]Message, *time.Time, error)
	CreateMessage(ctx context.Context, userID, conversationID, body string) (Message, string, error)
	MarkRead(ctx context.Context, userID, conversationID string) (ReadReceipt, string, error)
	Clear(ctx context.Context, userID, conversationID string) error
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

// conversationSQL lists the conversations of $1. A participant row only exists
// for members, and conversations are deleted on unmatch/block, so membership
// alone authorises access. Messages older than the user's cleared_at are
// ignored (local deletion).
const conversationSQL = `
	SELECT c.id, m.id, m.created_at,
	       p.user_id, p.first_name, p.birthdate, u.is_demo,
	       COALESCE((SELECT ph.storage_key FROM photos ph WHERE ph.user_id = p.user_id ORDER BY ph.position LIMIT 1), ''),
	       lm.id, lm.sender_id, lm.body, lm.created_at,
	       (SELECT COUNT(*) FROM messages um
	         WHERE um.conversation_id = c.id AND um.sender_id <> $1
	           AND um.created_at > GREATEST(COALESCE(me.last_read_at, '-infinity'), COALESCE(me.cleared_at, '-infinity'))),
	       other.last_read_at,
	       GREATEST(COALESCE(c.last_message_at, c.created_at), COALESCE(me.cleared_at, '-infinity')) AS sort_at
	FROM conversation_participants me
	JOIN conversations c ON c.id = me.conversation_id
	JOIN matches m ON m.id = c.match_id AND m.unmatched_at IS NULL
	JOIN conversation_participants other ON other.conversation_id = c.id AND other.user_id <> me.user_id
	JOIN profiles p ON p.user_id = other.user_id
	JOIN users u ON u.id = other.user_id
	LEFT JOIN LATERAL (
		SELECT msg.id, msg.sender_id, msg.body, msg.created_at
		FROM messages msg
		WHERE msg.conversation_id = c.id AND msg.created_at > COALESCE(me.cleared_at, '-infinity')
		ORDER BY msg.created_at DESC, msg.id DESC
		LIMIT 1
	) lm ON TRUE
	WHERE me.user_id = $1
	  AND NOT EXISTS (
	    SELECT 1 FROM blocks b
	    WHERE (b.blocker_id = me.user_id AND b.blocked_id = other.user_id)
	       OR (b.blocker_id = other.user_id AND b.blocked_id = me.user_id)
	  )
`

func scanConversation(row pgx.Row) (Conversation, string, error) {
	var c Conversation
	var birthdate time.Time
	var photoKey string
	var lmID, lmSender, lmBody *string
	var lmAt *time.Time
	err := row.Scan(&c.ID, &c.MatchID, &c.MatchedAt,
		&c.Peer.ID, &c.Peer.FirstName, &birthdate, &c.Peer.IsDemo, &photoKey,
		&lmID, &lmSender, &lmBody, &lmAt,
		&c.UnreadCount, &c.PeerLastReadAt, &c.SortAt)
	if err != nil {
		return c, "", err
	}
	c.Peer.Age = profiles.AgeAt(birthdate, time.Now())
	if lmID != nil {
		c.LastMessage = &Message{ID: *lmID, ConversationID: c.ID, SenderID: *lmSender, Body: *lmBody, CreatedAt: *lmAt}
	}
	return c, photoKey, nil
}

func (r *PGRepository) ListConversations(ctx context.Context, userID string, limit int, cursor *httpx.Cursor) ([]Conversation, []string, error) {
	args := []any{userID, limit}
	filter := ""
	if cursor != nil {
		filter = ` AND (GREATEST(COALESCE(c.last_message_at, c.created_at), COALESCE(me.cleared_at, '-infinity')), c.id) < ($3, $4::uuid)`
		args = append(args, cursor.At, cursor.ID)
	}
	rows, err := r.dbPool.Query(ctx, conversationSQL+filter+`
		ORDER BY sort_at DESC, c.id DESC
		LIMIT $2
	`, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var conversations []Conversation
	var keys []string
	for rows.Next() {
		c, key, err := scanConversation(rows)
		if err != nil {
			return nil, nil, err
		}
		conversations = append(conversations, c)
		keys = append(keys, key)
	}
	return conversations, keys, rows.Err()
}

func (r *PGRepository) GetConversation(ctx context.Context, userID, conversationID string) (Conversation, string, error) {
	c, key, err := scanConversation(r.dbPool.QueryRow(ctx, conversationSQL+` AND c.id = $2`, userID, conversationID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Conversation{}, "", ErrConversationNotFound
	}
	return c, key, err
}

// membership returns the caller's participant state or ErrConversationNotFound.
func membership(ctx context.Context, q pgx.Tx, userID, conversationID string) (clearedAt *time.Time, peerID string, err error) {
	err = q.QueryRow(ctx, `
		SELECT me.cleared_at, other.user_id
		FROM conversation_participants me
		JOIN conversations c ON c.id = me.conversation_id
		JOIN matches m ON m.id = c.match_id AND m.unmatched_at IS NULL
		JOIN conversation_participants other ON other.conversation_id = c.id AND other.user_id <> me.user_id
		WHERE me.conversation_id = $1 AND me.user_id = $2
		  AND NOT EXISTS (
		    SELECT 1 FROM blocks b
		    WHERE (b.blocker_id = me.user_id AND b.blocked_id = other.user_id)
		       OR (b.blocker_id = other.user_id AND b.blocked_id = me.user_id)
		  )
		FOR SHARE OF c
	`, conversationID, userID).Scan(&clearedAt, &peerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrConversationNotFound
	}
	return clearedAt, peerID, err
}

func (r *PGRepository) ListMessages(ctx context.Context, userID, conversationID string, limit int, before *httpx.Cursor) ([]Message, *time.Time, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	clearedAt, peerID, err := membership(ctx, tx, userID, conversationID)
	if err != nil {
		return nil, nil, err
	}

	args := []any{conversationID, clearedAt, limit}
	filter := ""
	if before != nil {
		filter = ` AND (created_at, id) < ($4, $5::uuid)`
		args = append(args, before.At, before.ID)
	}
	rows, err := tx.Query(ctx, `
		SELECT id, conversation_id, sender_id, body, created_at
		FROM messages
		WHERE conversation_id = $1 AND created_at > COALESCE($2::timestamptz, '-infinity')`+filter+`
		ORDER BY created_at DESC, id DESC
		LIMIT $3
	`, args...)
	if err != nil {
		return nil, nil, err
	}
	messages, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Message, error) {
		var m Message
		err := row.Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.CreatedAt)
		return m, err
	})
	if err != nil {
		return nil, nil, err
	}

	var peerReadAt *time.Time
	if err := tx.QueryRow(ctx, `
		SELECT last_read_at FROM conversation_participants WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, peerID).Scan(&peerReadAt); err != nil {
		return nil, nil, err
	}
	return messages, peerReadAt, nil
}

func (r *PGRepository) CreateMessage(ctx context.Context, userID, conversationID, body string) (Message, string, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return Message{}, "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, peerID, err := membership(ctx, tx, userID, conversationID)
	if err != nil {
		return Message{}, "", err
	}

	var m Message
	if err := tx.QueryRow(ctx, `
		INSERT INTO messages (conversation_id, sender_id, body) VALUES ($1, $2, $3)
		RETURNING id, conversation_id, sender_id, body, created_at
	`, conversationID, userID, body).Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.CreatedAt); err != nil {
		return Message{}, "", err
	}
	if _, err := tx.Exec(ctx, `UPDATE conversations SET last_message_at = $2 WHERE id = $1`, conversationID, m.CreatedAt); err != nil {
		return Message{}, "", err
	}
	// Sending implies having read everything before.
	if _, err := tx.Exec(ctx, `
		UPDATE conversation_participants SET last_read_at = $3 WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, userID, m.CreatedAt); err != nil {
		return Message{}, "", err
	}
	return m, peerID, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, conversationID string) (ReadReceipt, string, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return ReadReceipt{}, "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, peerID, err := membership(ctx, tx, userID, conversationID)
	if err != nil {
		return ReadReceipt{}, "", err
	}
	receipt := ReadReceipt{ConversationID: conversationID, UserID: userID}
	if err := tx.QueryRow(ctx, `
		UPDATE conversation_participants SET last_read_at = clock_timestamp()
		WHERE conversation_id = $1 AND user_id = $2
		RETURNING last_read_at
	`, conversationID, userID).Scan(&receipt.ReadAt); err != nil {
		return ReadReceipt{}, "", err
	}
	return receipt, peerID, tx.Commit(ctx)
}

func (r *PGRepository) Clear(ctx context.Context, userID, conversationID string) error {
	tag, err := r.dbPool.Exec(ctx, `
		UPDATE conversation_participants SET cleared_at = clock_timestamp(), last_read_at = clock_timestamp()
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
