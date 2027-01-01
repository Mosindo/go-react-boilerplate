package chat

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoNotFound = errors.New("chat: conversation not accessible")

// access describes the caller's membership in a conversation.
type access struct {
	PeerID         string
	PeerLastReadAt *time.Time
	// HiddenAt is when the caller deleted the conversation locally. Messages
	// older than this stay invisible to the caller (but not to the peer).
	HiddenAt *time.Time
}

type conversationRow struct {
	Conversation
	PeerPhotoID *string
}

type Repository interface {
	ListConversations(ctx context.Context, userID string, cursor *httpx.Cursor, limit int, conversationID *string) ([]conversationRow, error)
	Access(ctx context.Context, userID, conversationID string) (access, error)
	ListMessages(ctx context.Context, conversationID string, after *time.Time, cursor *httpx.Cursor, limit int) ([]Message, error)
	CreateMessage(ctx context.Context, conversationID, senderID, body, clientID string) (msg Message, created bool, err error)
	NeedsAlert(ctx context.Context, recipientID string, msg Message) (bool, error)
	MarkRead(ctx context.Context, userID, conversationID string) (time.Time, error)
	Hide(ctx context.Context, userID, conversationID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// activeConversationSQL restricts to conversations whose match is still
// active and where neither side blocked the other.
const activeConversationSQL = `
	m.unmatched_at IS NULL
	AND NOT EXISTS (
		SELECT 1 FROM blocks b
		WHERE (b.blocker_id = cp.user_id AND b.blocked_id = op.user_id)
		   OR (b.blocker_id = op.user_id AND b.blocked_id = cp.user_id)
	)`

func (r *PGRepository) ListConversations(ctx context.Context, userID string, cursor *httpx.Cursor, limit int, conversationID *string) ([]conversationRow, error) {
	var cursorAt *time.Time
	var cursorID *string
	if cursor != nil {
		cursorAt, cursorID = &cursor.At, &cursor.ID
	}
	rows, err := r.db.Query(ctx, `
		SELECT c.id, m.id, m.created_at,
		       op.user_id, p.first_name, p.is_demo,
		       (SELECT ph.id::text FROM photos ph WHERE ph.user_id = op.user_id ORDER BY ph.position LIMIT 1),
		       lm.id, lm.sender_id, lm.body, lm.created_at,
		       (SELECT count(*) FROM (
		           SELECT 1 FROM messages um
		           WHERE um.conversation_id = c.id
		             AND um.sender_id <> cp.user_id
		             AND um.created_at > COALESCE(cp.last_read_at, '-infinity'::timestamptz)
		           LIMIT 100
		       ) unread),
		       op.last_read_at,
		       COALESCE(c.last_message_at, c.created_at) AS activity_at
		FROM conversation_participants cp
		JOIN conversations c ON c.id = cp.conversation_id
		JOIN matches m ON m.id = c.match_id
		JOIN conversation_participants op ON op.conversation_id = c.id AND op.user_id <> cp.user_id
		JOIN profiles p ON p.user_id = op.user_id
		LEFT JOIN LATERAL (
		    SELECT id, sender_id, body, created_at FROM messages
		    WHERE conversation_id = c.id
		      AND (cp.hidden_at IS NULL OR created_at > cp.hidden_at)
		    ORDER BY created_at DESC, id DESC
		    LIMIT 1
		) lm ON TRUE
		WHERE cp.user_id = $1
		  AND `+activeConversationSQL+`
		  AND (cp.hidden_at IS NULL OR (c.last_message_at IS NOT NULL AND c.last_message_at > cp.hidden_at))
		  AND ($2::timestamptz IS NULL OR (COALESCE(c.last_message_at, c.created_at), c.id) < ($2, $3::uuid))
		  AND ($5::uuid IS NULL OR c.id = $5::uuid)
		ORDER BY activity_at DESC, c.id DESC
		LIMIT $4
	`, userID, cursorAt, cursorID, limit, conversationID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (conversationRow, error) {
		var c conversationRow
		var msgID, msgSender, msgBody *string
		var msgAt *time.Time
		err := row.Scan(&c.ID, &c.MatchID, &c.MatchedAt,
			&c.Peer.UserID, &c.Peer.FirstName, &c.Peer.IsDemo, &c.PeerPhotoID,
			&msgID, &msgSender, &msgBody, &msgAt,
			&c.UnreadCount, &c.PeerLastReadAt, &c.LastActivityAt)
		if err != nil {
			return c, err
		}
		if msgID != nil {
			c.LastMessage = &Message{ID: *msgID, ConversationID: c.ID, SenderID: *msgSender, Body: *msgBody, CreatedAt: *msgAt}
		}
		return c, nil
	})
}

// Access returns the peer of an active conversation the user belongs to.
// Any other case (not a participant, unmatched, blocked) is "not found" so
// that conversation ids cannot be probed.
func (r *PGRepository) Access(ctx context.Context, userID, conversationID string) (access, error) {
	var a access
	err := r.db.QueryRow(ctx, `
		SELECT op.user_id, op.last_read_at, cp.hidden_at
		FROM conversation_participants cp
		JOIN conversations c ON c.id = cp.conversation_id
		JOIN matches m ON m.id = c.match_id
		JOIN conversation_participants op ON op.conversation_id = c.id AND op.user_id <> cp.user_id
		WHERE cp.conversation_id = $1 AND cp.user_id = $2
		  AND `+activeConversationSQL+`
	`, conversationID, userID).Scan(&a.PeerID, &a.PeerLastReadAt, &a.HiddenAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return access{}, errRepoNotFound
	}
	return a, err
}

// ListMessages pages through a conversation, newest first. When after is
// set, only messages strictly newer than it are returned.
func (r *PGRepository) ListMessages(ctx context.Context, conversationID string, after *time.Time, cursor *httpx.Cursor, limit int) ([]Message, error) {
	var cursorAt *time.Time
	var cursorID *string
	if cursor != nil {
		cursorAt, cursorID = &cursor.At, &cursor.ID
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, conversation_id, sender_id, body, created_at
		FROM messages
		WHERE conversation_id = $1
		  AND ($2::timestamptz IS NULL OR (created_at, id) < ($2, $3::uuid))
		  AND ($5::timestamptz IS NULL OR created_at > $5)
		ORDER BY created_at DESC, id DESC
		LIMIT $4
	`, conversationID, cursorAt, cursorID, limit, after)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Message, error) {
		var m Message
		err := row.Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.CreatedAt)
		return m, err
	})
}

// CreateMessage stores a message. When clientID is set and was already used by
// the sender in this conversation, it returns that earlier message instead,
// with created = false.
func (r *PGRepository) CreateMessage(ctx context.Context, conversationID, senderID, body, clientID string) (Message, bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Message{}, false, err
	}
	defer tx.Rollback(ctx)

	// Re-check the match inside the transaction: unmatch, block and report all
	// end it by updating this row, so the shared lock guarantees that nothing
	// is delivered once one of them has committed.
	var matchID string
	err = tx.QueryRow(ctx, `
		SELECT m.id FROM matches m
		JOIN conversations c ON c.match_id = m.id
		WHERE c.id = $1 AND m.unmatched_at IS NULL
		FOR SHARE OF m
	`, conversationID).Scan(&matchID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, false, errRepoNotFound
	}
	if err != nil {
		return Message{}, false, err
	}

	var m Message
	err = tx.QueryRow(ctx, `
		INSERT INTO messages (conversation_id, sender_id, body, client_id) VALUES ($1, $2, $3, NULLIF($4, ''))
		ON CONFLICT (conversation_id, sender_id, client_id) WHERE client_id IS NOT NULL DO NOTHING
		RETURNING id, conversation_id, sender_id, body, created_at
	`, conversationID, senderID, body, clientID).Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `
			SELECT id, conversation_id, sender_id, body, created_at FROM messages
			WHERE conversation_id = $1 AND sender_id = $2 AND client_id = $3
		`, conversationID, senderID, clientID).Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.CreatedAt)
		return m, false, err
	}
	if err != nil {
		return Message{}, false, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE conversations SET last_message_at = GREATEST(last_message_at, $2) WHERE id = $1
	`, conversationID, m.CreatedAt); err != nil {
		return Message{}, false, err
	}
	// Sending a message counts as having read the conversation.
	if _, err := tx.Exec(ctx, `
		UPDATE conversation_participants SET last_read_at = $3
		WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, senderID, m.CreatedAt); err != nil {
		return Message{}, false, err
	}
	return m, true, tx.Commit(ctx)
}

// NeedsAlert reports whether the recipient should be alerted of a message: it
// is still unread, the conversation is still open, and no unread message of the
// hour before has already alerted them.
func (r *PGRepository) NeedsAlert(ctx context.Context, recipientID string, msg Message) (bool, error) {
	var needed bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM conversation_participants cp
			JOIN conversations c ON c.id = cp.conversation_id
			JOIN matches m ON m.id = c.match_id
			WHERE cp.conversation_id = $1 AND cp.user_id = $2
			  AND m.unmatched_at IS NULL
			  AND (cp.last_read_at IS NULL OR cp.last_read_at < $4)
			  AND NOT EXISTS (
			    SELECT 1 FROM messages earlier
			    WHERE earlier.conversation_id = $1
			      AND earlier.sender_id <> $2
			      AND earlier.id <> $3
			      AND earlier.created_at <= $4
			      AND earlier.created_at > GREATEST(COALESCE(cp.last_read_at, '-infinity'::timestamptz), $4 - INTERVAL '1 hour')
			  )
		)
	`, msg.ConversationID, recipientID, msg.ID, msg.CreatedAt).Scan(&needed)
	return needed, err
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, conversationID string) (time.Time, error) {
	var readAt time.Time
	err := r.db.QueryRow(ctx, `
		UPDATE conversation_participants
		SET last_read_at = GREATEST(COALESCE(last_read_at, '-infinity'::timestamptz), NOW())
		WHERE conversation_id = $1 AND user_id = $2
		RETURNING last_read_at
	`, conversationID, userID).Scan(&readAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, errRepoNotFound
	}
	return readAt, err
}

func (r *PGRepository) Hide(ctx context.Context, userID, conversationID string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE conversation_participants SET hidden_at = NOW(), last_read_at = NOW()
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
