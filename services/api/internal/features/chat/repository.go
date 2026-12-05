package chat

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoNotFound = errors.New("not found")

type Repository interface {
	ListConversations(ctx context.Context, userID string, before *conversationCursor, limit int) ([]storedConversation, error)
	GetConversation(ctx context.Context, userID, conversationID string) (storedConversation, error)
	Participants(ctx context.Context, userID, conversationID string) (participants, error)
	ListMessages(ctx context.Context, conversationID string, clearedAt *time.Time, beforeID string, limit int) ([]Message, error)
	CreateMessage(ctx context.Context, conversationID, senderID, body string, clientMessageID *string) (Message, bool, error)
	MarkRead(ctx context.Context, userID, conversationID string) (time.Time, error)
	Clear(ctx context.Context, userID, conversationID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// conversationSelect lists the conversations of $1 with, in a single query,
// the other member, the last visible message and the unread count. A
// conversation cleared locally stays hidden until a newer message arrives.
const conversationSelect = `
SELECT c.id, c.match_id, m.created_at, other.user_id, COALESCE(c.last_message_at, c.created_at),
       lm.id, lm.sender_id, lm.body, lm.created_at,
       (SELECT COUNT(*) FROM messages um
         WHERE um.conversation_id = c.id
           AND um.sender_id <> $1
           AND um.created_at > COALESCE(GREATEST(me.last_read_at, me.cleared_at), '-infinity'::TIMESTAMPTZ)) AS unread
FROM conversation_participants me
JOIN conversations c ON c.id = me.conversation_id
JOIN matches m ON m.id = c.match_id
JOIN conversation_participants other ON other.conversation_id = c.id AND other.user_id <> $1
LEFT JOIN LATERAL (
	SELECT id, sender_id, body, created_at FROM messages
	WHERE conversation_id = c.id AND created_at > COALESCE(me.cleared_at, '-infinity'::TIMESTAMPTZ)
	ORDER BY created_at DESC, id DESC
	LIMIT 1
) lm ON TRUE
WHERE me.user_id = $1
  AND (me.cleared_at IS NULL OR c.last_message_at > me.cleared_at)
`

func scanConversation(row pgx.Row) (storedConversation, error) {
	var c storedConversation
	var lmID, lmSender, lmBody *string
	var lmCreated *time.Time
	if err := row.Scan(&c.ID, &c.MatchID, &c.MatchedAt, &c.OtherUserID, &c.ActivityAt, &lmID, &lmSender, &lmBody, &lmCreated, &c.UnreadCount); err != nil {
		return c, err
	}
	if lmID != nil {
		c.LastMessage = &MessagePreview{ID: *lmID, SenderID: *lmSender, Body: *lmBody, CreatedAt: *lmCreated}
	}
	return c, nil
}

func (r *PGRepository) ListConversations(ctx context.Context, userID string, before *conversationCursor, limit int) ([]storedConversation, error) {
	query := conversationSelect
	args := []any{userID, limit}
	if before != nil {
		// The cursor carries the activity time it was issued with, so a
		// conversation receiving a message meanwhile does not shift pages.
		query += ` AND (COALESCE(c.last_message_at, c.created_at), c.id) < ($3::TIMESTAMPTZ, $4::UUID)`
		args = append(args, before.ActivityAt, before.ID)
	}
	query += ` ORDER BY COALESCE(c.last_message_at, c.created_at) DESC, c.id DESC LIMIT $2`
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (storedConversation, error) { return scanConversation(row) })
}

func (r *PGRepository) GetConversation(ctx context.Context, userID, conversationID string) (storedConversation, error) {
	// The cleared filter is bypassed so a conversation can always be opened.
	c, err := scanConversation(r.db.QueryRow(ctx, `
SELECT c.id, c.match_id, m.created_at, other.user_id, COALESCE(c.last_message_at, c.created_at),
       lm.id, lm.sender_id, lm.body, lm.created_at,
       (SELECT COUNT(*) FROM messages um
         WHERE um.conversation_id = c.id AND um.sender_id <> $1
           AND um.created_at > COALESCE(GREATEST(me.last_read_at, me.cleared_at), '-infinity'::TIMESTAMPTZ))
FROM conversation_participants me
JOIN conversations c ON c.id = me.conversation_id
JOIN matches m ON m.id = c.match_id
JOIN conversation_participants other ON other.conversation_id = c.id AND other.user_id <> $1
LEFT JOIN LATERAL (
	SELECT id, sender_id, body, created_at FROM messages
	WHERE conversation_id = c.id AND created_at > COALESCE(me.cleared_at, '-infinity'::TIMESTAMPTZ)
	ORDER BY created_at DESC, id DESC LIMIT 1
) lm ON TRUE
WHERE me.user_id = $1 AND c.id = $2
`, userID, conversationID))
	if errors.Is(err, pgx.ErrNoRows) {
		return storedConversation{}, errRepoNotFound
	}
	return c, err
}

// Participants is the authorisation gate of every conversation operation:
// it only succeeds if userID is a member of the conversation.
func (r *PGRepository) Participants(ctx context.Context, userID, conversationID string) (participants, error) {
	var p participants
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
	`, userID, conversationID).Scan(&p.OtherUserID, &p.ClearedAt, &p.OtherLastReadAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return participants{}, errRepoNotFound
	}
	return p, err
}

func (r *PGRepository) ListMessages(ctx context.Context, conversationID string, clearedAt *time.Time, beforeID string, limit int) ([]Message, error) {
	query := `
		SELECT id, conversation_id, sender_id, body, client_message_id::TEXT, created_at
		FROM messages
		WHERE conversation_id = $1 AND created_at > COALESCE($2::TIMESTAMPTZ, '-infinity'::TIMESTAMPTZ)`
	args := []any{conversationID, clearedAt, limit}
	if beforeID != "" {
		query += ` AND (created_at, id) < (SELECT created_at, id FROM messages WHERE id = $4 AND conversation_id = $1)`
		args = append(args, beforeID)
	}
	query += ` ORDER BY created_at DESC, id DESC LIMIT $3`
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Message, error) {
		var m Message
		err := row.Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.ClientMessageID, &m.CreatedAt)
		return m, err
	})
}

// CreateMessage is idempotent on (sender, clientMessageID): a retried send
// returns the original message with created=false.
func (r *PGRepository) CreateMessage(ctx context.Context, conversationID, senderID, body string, clientMessageID *string) (Message, bool, error) {
	var m Message
	created := false
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO messages (conversation_id, sender_id, body, client_message_id)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (sender_id, client_message_id) WHERE client_message_id IS NOT NULL DO NOTHING
			RETURNING id, conversation_id, sender_id, body, client_message_id::TEXT, created_at
		`, conversationID, senderID, body, clientMessageID).Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.ClientMessageID, &m.CreatedAt)
		if errors.Is(err, pgx.ErrNoRows) && clientMessageID != nil {
			return tx.QueryRow(ctx, `
				SELECT id, conversation_id, sender_id, body, client_message_id::TEXT, created_at
				FROM messages WHERE sender_id = $1 AND client_message_id = $2 AND conversation_id = $3
			`, senderID, *clientMessageID, conversationID).Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.ClientMessageID, &m.CreatedAt)
		}
		if err != nil {
			return err
		}
		created = true
		if _, err := tx.Exec(ctx, `UPDATE conversations SET last_message_at = $2 WHERE id = $1`, conversationID, m.CreatedAt); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			UPDATE conversation_participants SET last_read_at = $3 WHERE conversation_id = $1 AND user_id = $2
		`, conversationID, senderID, m.CreatedAt)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, false, errRepoNotFound
	}
	return m, created, err
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, conversationID string) (time.Time, error) {
	var readAt time.Time
	err := r.db.QueryRow(ctx, `
		UPDATE conversation_participants SET last_read_at = clock_timestamp()
		WHERE conversation_id = $1 AND user_id = $2
		RETURNING last_read_at
	`, conversationID, userID).Scan(&readAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, errRepoNotFound
	}
	return readAt, err
}

func (r *PGRepository) Clear(ctx context.Context, userID, conversationID string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE conversation_participants
		SET cleared_at = clock_timestamp(), last_read_at = clock_timestamp()
		WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errRepoNotFound
	}
	return nil
}
