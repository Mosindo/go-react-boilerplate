package chat

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrConversationNotFound is returned for missing conversations AND for
// conversations the caller does not belong to, so existence never leaks.
var ErrConversationNotFound = errors.New("conversation not found")

type Repository interface {
	List(ctx context.Context, userID string, limit, offset int) ([]Conversation, error)
	Access(ctx context.Context, userID, conversationID string) (Access, error)
	Messages(ctx context.Context, conversationID string, after *time.Time, beforeID string, limit int) ([]Message, error)
	Create(ctx context.Context, conversationID, senderID, content string) (Message, error)
	MarkRead(ctx context.Context, userID, conversationID string) (time.Time, error)
	Clear(ctx context.Context, userID, conversationID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// activeJoins + activeFilter restrict to conversations of an active match without any
// block between the two members.
const activeJoins = `
	JOIN conversations c ON c.id = me.conversation_id
	JOIN matches m ON m.id = c.match_id AND m.unmatched_at IS NULL
	JOIN conversation_participants peer ON peer.conversation_id = c.id AND peer.user_id <> me.user_id`

const activeFilter = `
	WHERE NOT EXISTS (
		SELECT 1 FROM blocks b
		WHERE (b.blocker_user_id = me.user_id AND b.blocked_user_id = peer.user_id)
		   OR (b.blocker_user_id = peer.user_id AND b.blocked_user_id = me.user_id)
	)`

func (r *PGRepository) List(ctx context.Context, userID string, limit, offset int) ([]Conversation, error) {
	rows, err := r.db.Query(ctx, `
		SELECT c.id, m.id, m.created_at, peer.user_id, p.first_name,
		       COALESCE(ph.id::text, ''),
		       lm.id, lm.sender_user_id, lm.content, lm.created_at,
		       (SELECT COUNT(*) FROM messages um
		         WHERE um.conversation_id = c.id
		           AND um.sender_user_id <> me.user_id
		           AND um.created_at > COALESCE(me.last_read_at, '-infinity')
		           AND um.created_at > COALESCE(me.cleared_at, '-infinity'))
		FROM conversation_participants me
		`+activeJoins+`
		JOIN profiles p ON p.user_id = peer.user_id
		LEFT JOIN LATERAL (
			SELECT id FROM photos WHERE user_id = peer.user_id ORDER BY position LIMIT 1
		) ph ON TRUE
		LEFT JOIN LATERAL (
			SELECT x.id::text AS id, x.sender_user_id::text AS sender_user_id, x.content, x.created_at
			FROM messages x
			WHERE x.conversation_id = c.id AND x.created_at > COALESCE(me.cleared_at, '-infinity')
			ORDER BY x.created_at DESC, x.id DESC
			LIMIT 1
		) lm ON TRUE
		`+activeFilter+`
		  AND me.user_id = $1
		  AND (me.cleared_at IS NULL OR lm.id IS NOT NULL)
		ORDER BY COALESCE(lm.created_at, m.created_at) DESC, c.id
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Conversation, 0, limit)
	for rows.Next() {
		var conv Conversation
		var lmID, lmSender, lmContent *string
		var lmCreated *time.Time
		if err := rows.Scan(&conv.ID, &conv.MatchID, &conv.MatchedAt, &conv.Peer.UserID, &conv.Peer.FirstName,
			&conv.Peer.PhotoID, &lmID, &lmSender, &lmContent, &lmCreated, &conv.UnreadCount); err != nil {
			return nil, err
		}
		if lmID != nil {
			conv.LastMessage = &Message{ID: *lmID, ConversationID: conv.ID, SenderUserID: *lmSender, Content: *lmContent, CreatedAt: *lmCreated}
		}
		out = append(out, conv)
	}
	return out, rows.Err()
}

func (r *PGRepository) Access(ctx context.Context, userID, conversationID string) (Access, error) {
	var a Access
	err := r.db.QueryRow(ctx, `
		SELECT c.id, m.id, peer.user_id, me.cleared_at, peer.last_read_at
		FROM conversation_participants me
		`+activeJoins+activeFilter+`
		  AND me.user_id = $1 AND me.conversation_id = $2
	`, userID, conversationID).Scan(&a.ConversationID, &a.MatchID, &a.PeerUserID, &a.ClearedAt, &a.PeerLastReadAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Access{}, ErrConversationNotFound
	}
	return a, err
}

// Messages returns up to limit messages, newest first, strictly older than
// beforeID (cursor) and newer than after (the member's clear marker).
func (r *PGRepository) Messages(ctx context.Context, conversationID string, after *time.Time, beforeID string, limit int) ([]Message, error) {
	var before any
	if beforeID != "" {
		before = beforeID
	}
	rows, err := r.db.Query(ctx, `
		SELECT msg.id, msg.conversation_id, msg.sender_user_id, msg.content, msg.created_at
		FROM messages msg
		WHERE msg.conversation_id = $1
		  AND msg.created_at > COALESCE($2::timestamptz, '-infinity')
		  AND ($3::uuid IS NULL OR (msg.created_at, msg.id) < (
		        SELECT cur.created_at, cur.id FROM messages cur WHERE cur.id = $3::uuid AND cur.conversation_id = $1))
		ORDER BY msg.created_at DESC, msg.id DESC
		LIMIT $4
	`, conversationID, after, before, limit)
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
	return out, rows.Err()
}

func (r *PGRepository) Create(ctx context.Context, conversationID, senderID, content string) (Message, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Message{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var m Message
	if err := tx.QueryRow(ctx, `
		INSERT INTO messages (conversation_id, sender_user_id, content)
		VALUES ($1, $2, $3)
		RETURNING id, conversation_id, sender_user_id, content, created_at
	`, conversationID, senderID, content).Scan(&m.ID, &m.ConversationID, &m.SenderUserID, &m.Content, &m.CreatedAt); err != nil {
		return Message{}, err
	}
	// Sending implies having read everything before.
	if _, err := tx.Exec(ctx, `
		UPDATE conversation_participants SET last_read_at = $3
		WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, senderID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE conversations SET updated_at = $2 WHERE id = $1`, conversationID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	return m, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, conversationID string) (time.Time, error) {
	var at time.Time
	err := r.db.QueryRow(ctx, `
		UPDATE conversation_participants
		SET last_read_at = GREATEST(COALESCE(last_read_at, '-infinity'), NOW())
		WHERE conversation_id = $1 AND user_id = $2
		RETURNING last_read_at
	`, conversationID, userID).Scan(&at)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, ErrConversationNotFound
	}
	return at, err
}

func (r *PGRepository) Clear(ctx context.Context, userID, conversationID string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE conversation_participants
		SET cleared_at = NOW(), last_read_at = GREATEST(COALESCE(last_read_at, '-infinity'), NOW())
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
