package chat

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrRepositoryNotFound = errors.New("conversation not found")

type Repository interface {
	List(ctx context.Context, userID string, before *time.Time, limit int) ([]StoredConversation, error)
	Get(ctx context.Context, userID, conversationID string) (StoredConversation, error)
	CountUnreadConversations(ctx context.Context, userID string) (int, error)
	Membership(ctx context.Context, userID, conversationID string) (Membership, error)
	Messages(ctx context.Context, conversationID string, after *time.Time, before *time.Time, limit int) ([]Message, error)
	Insert(ctx context.Context, conversationID, senderID, body string) (Message, error)
	MarkRead(ctx context.Context, userID, conversationID string) (time.Time, error)
	Clear(ctx context.Context, userID, conversationID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// conversationSelect lists the caller's conversations. A conversation the
// caller cleared stays hidden until a newer message arrives. Unread counts
// are capped so the query cost stays bounded per row.
const conversationSelect = `
	SELECT c.id, c.match_id, other.user_id::text, c.created_at,
	       COALESCE(c.last_message_at, c.created_at) AS activity_at,
	       other.last_read_at,
	       (SELECT COUNT(*) FROM (
	          SELECT 1 FROM messages m
	          WHERE m.conversation_id = c.id AND m.sender_id <> $1
	            AND m.created_at > COALESCE(me.last_read_at, '-infinity')
	            AND m.created_at > COALESCE(me.cleared_at, '-infinity')
	          LIMIT 99) u) AS unread,
	       lm.id, lm.sender_id, lm.body, lm.created_at
	FROM conversation_participants me
	JOIN conversations c ON c.id = me.conversation_id
	JOIN conversation_participants other ON other.conversation_id = c.id AND other.user_id <> me.user_id
	LEFT JOIN LATERAL (
	  SELECT m.id::text, m.sender_id::text, m.body, m.created_at FROM messages m
	  WHERE m.conversation_id = c.id AND m.created_at > COALESCE(me.cleared_at, '-infinity')
	  ORDER BY m.created_at DESC, m.id DESC LIMIT 1
	) lm(id, sender_id, body, created_at) ON TRUE
	WHERE me.user_id = $1
	  AND (me.cleared_at IS NULL OR c.last_message_at > me.cleared_at)
`

func scanConversation(row pgx.CollectableRow) (StoredConversation, error) {
	var c StoredConversation
	var lmID, lmSender, lmBody *string
	var lmAt *time.Time
	err := row.Scan(&c.ID, &c.MatchID, &c.OtherUserID, &c.CreatedAt, &c.ActivityAt, &c.OtherLastReadAt,
		&c.UnreadCount, &lmID, &lmSender, &lmBody, &lmAt)
	if err != nil {
		return c, err
	}
	if lmID != nil {
		c.LastMessage = &MessagePreview{ID: *lmID, SenderID: *lmSender, Body: *lmBody, CreatedAt: *lmAt}
	}
	return c, nil
}

func (r *PGRepository) List(ctx context.Context, userID string, before *time.Time, limit int) ([]StoredConversation, error) {
	rows, err := r.db.Query(ctx, conversationSelect+`
	  AND ($2::timestamptz IS NULL OR COALESCE(c.last_message_at, c.created_at) < $2)
	ORDER BY activity_at DESC, c.id DESC
	LIMIT $3`, userID, before, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanConversation)
}

func (r *PGRepository) Get(ctx context.Context, userID, conversationID string) (StoredConversation, error) {
	// Get does not apply the "cleared" filter so a cleared conversation can
	// still be reopened from a notification or the match list.
	rows, err := r.db.Query(ctx, `
	SELECT c.id, c.match_id, other.user_id::text, c.created_at,
	       COALESCE(c.last_message_at, c.created_at), other.last_read_at, 0,
	       NULL::text, NULL::text, NULL::text, NULL::timestamptz
	FROM conversation_participants me
	JOIN conversations c ON c.id = me.conversation_id
	JOIN conversation_participants other ON other.conversation_id = c.id AND other.user_id <> me.user_id
	WHERE me.user_id = $1 AND c.id = $2`, userID, conversationID)
	if err != nil {
		return StoredConversation{}, err
	}
	conv, err := pgx.CollectExactlyOneRow(rows, scanConversation)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredConversation{}, ErrRepositoryNotFound
	}
	return conv, err
}

func (r *PGRepository) CountUnreadConversations(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM conversation_participants me
		JOIN conversations c ON c.id = me.conversation_id
		WHERE me.user_id = $1
		  AND c.last_message_at IS NOT NULL
		  AND c.last_message_at > COALESCE(me.last_read_at, '-infinity')
		  AND c.last_message_at > COALESCE(me.cleared_at, '-infinity')
		  AND EXISTS (
		    SELECT 1 FROM messages m
		    WHERE m.conversation_id = c.id AND m.sender_id <> $1
		      AND m.created_at > COALESCE(me.last_read_at, '-infinity')
		      AND m.created_at > COALESCE(me.cleared_at, '-infinity')
		  )
	`, userID).Scan(&n)
	return n, err
}

// Membership is the authorization gate: it only succeeds when the caller is
// a participant of a conversation whose match still exists.
func (r *PGRepository) Membership(ctx context.Context, userID, conversationID string) (Membership, error) {
	var m Membership
	err := r.db.QueryRow(ctx, `
		SELECT c.id, c.match_id, other.user_id::text, me.cleared_at, other.last_read_at
		FROM conversation_participants me
		JOIN conversations c ON c.id = me.conversation_id
		JOIN conversation_participants other ON other.conversation_id = c.id AND other.user_id <> me.user_id
		WHERE me.user_id = $1 AND me.conversation_id = $2
	`, userID, conversationID).Scan(&m.ConversationID, &m.MatchID, &m.OtherUserID, &m.ClearedAt, &m.OtherLastRead)
	if errors.Is(err, pgx.ErrNoRows) {
		return Membership{}, ErrRepositoryNotFound
	}
	return m, err
}

func (r *PGRepository) Messages(ctx context.Context, conversationID string, after *time.Time, before *time.Time, limit int) ([]Message, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, conversation_id, sender_id, body, created_at
		FROM messages
		WHERE conversation_id = $1
		  AND ($2::timestamptz IS NULL OR created_at > $2)
		  AND ($3::timestamptz IS NULL OR created_at < $3)
		ORDER BY created_at DESC, id DESC
		LIMIT $4
	`, conversationID, after, before, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Message, error) {
		var m Message
		err := row.Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.CreatedAt)
		return m, err
	})
}

func (r *PGRepository) Insert(ctx context.Context, conversationID, senderID, body string) (Message, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Message{}, err
	}
	defer tx.Rollback(ctx)
	var m Message
	err = tx.QueryRow(ctx, `
		INSERT INTO messages (conversation_id, sender_id, body)
		SELECT $1, $2, $3
		WHERE EXISTS (SELECT 1 FROM conversation_participants WHERE conversation_id = $1 AND user_id = $2)
		RETURNING id, conversation_id, sender_id, body, created_at
	`, conversationID, senderID, body).Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, ErrRepositoryNotFound
	}
	if err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE conversations SET last_message_at = $2 WHERE id = $1`, conversationID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	// Sending a message implies having read the conversation.
	if _, err := tx.Exec(ctx, `
		UPDATE conversation_participants SET last_read_at = $3 WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, senderID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	return m, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, conversationID string) (time.Time, error) {
	var readAt time.Time
	err := r.db.QueryRow(ctx, `
		UPDATE conversation_participants SET last_read_at = clock_timestamp()
		WHERE conversation_id = $1 AND user_id = $2
		RETURNING last_read_at
	`, conversationID, userID).Scan(&readAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, ErrRepositoryNotFound
	}
	return readAt, err
}

func (r *PGRepository) Clear(ctx context.Context, userID, conversationID string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE conversation_participants SET cleared_at = clock_timestamp(), last_read_at = clock_timestamp()
		WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRepositoryNotFound
	}
	return nil
}
