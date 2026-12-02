package chat

import (
	"context"
	"errors"
	"strconv"
	"time"

	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoNotFound = errors.New("conversation not found")

type Repository interface {
	ListConversations(ctx context.Context, userID string, cursor *httpx.Cursor, limit int, onlyID string) ([]storedConversation, error)
	ListMessages(ctx context.Context, userID, conversationID string, before *httpx.Cursor, limit int) ([]Message, *time.Time, error)
	CreateMessage(ctx context.Context, userID, conversationID, body string) (Message, string, error)
	MarkRead(ctx context.Context, userID, conversationID string) (time.Time, string, error)
	Hide(ctx context.Context, userID, conversationID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// accessPredicate restricts a conversation alias "c" to participant $1 with an active
// match and no block between the two members. Every chat query embeds it, so a member can
// never read or write a conversation they do not belong to.
const accessPredicate = `
	EXISTS (SELECT 1 FROM conversation_participants me WHERE me.conversation_id = c.id AND me.user_id = $1)
	AND EXISTS (SELECT 1 FROM matches m WHERE m.id = c.match_id AND m.ended_at IS NULL)
	AND NOT EXISTS (
		SELECT 1 FROM conversation_participants other
		JOIN blocks b ON (b.blocker_user_id = $1 AND b.blocked_user_id = other.user_id)
		              OR (b.blocker_user_id = other.user_id AND b.blocked_user_id = $1)
		WHERE other.conversation_id = c.id AND other.user_id <> $1
	)`

func (r *PGRepository) ListConversations(ctx context.Context, userID string, cursor *httpx.Cursor, limit int, onlyID string) ([]storedConversation, error) {
	args := []any{userID, limit}
	extra := ""
	if cursor != nil {
		args = append(args, cursor.At, cursor.ID)
		extra += ` AND (COALESCE(c.last_message_at, c.created_at), c.id) < ($3, $4::uuid)`
	}
	if onlyID != "" {
		args = append(args, onlyID)
		extra += ` AND c.id = $` + strconv.Itoa(len(args)) + `::uuid`
	}
	rows, err := r.db.Query(ctx, `
		SELECT c.id, c.match_id, m.created_at, peer.user_id,
		       COALESCE(c.last_message_at, c.created_at) AS sort_at,
		       lm.id, lm.sender_user_id, lm.body, lm.created_at,
		       (SELECT count(*) FROM messages x
		         WHERE x.conversation_id = c.id AND x.sender_user_id <> $1
		           AND x.created_at > COALESCE(me.last_read_at, '-infinity')
		           AND x.created_at > COALESCE(me.hidden_at, '-infinity'))::int,
		       peer.last_read_at
		FROM conversation_participants me
		JOIN conversations c ON c.id = me.conversation_id
		JOIN matches m ON m.id = c.match_id AND m.ended_at IS NULL
		JOIN conversation_participants peer ON peer.conversation_id = c.id AND peer.user_id <> $1
		LEFT JOIN LATERAL (
			SELECT id, sender_user_id, body, created_at FROM messages
			WHERE conversation_id = c.id AND created_at > COALESCE(me.hidden_at, '-infinity')
			ORDER BY created_at DESC, id DESC LIMIT 1
		) lm ON TRUE
		WHERE me.user_id = $1
		  AND (me.hidden_at IS NULL OR c.last_message_at > me.hidden_at)
		  AND NOT EXISTS (
			SELECT 1 FROM blocks b
			WHERE (b.blocker_user_id = $1 AND b.blocked_user_id = peer.user_id)
			   OR (b.blocker_user_id = peer.user_id AND b.blocked_user_id = $1)
		  )
		  `+extra+`
		ORDER BY sort_at DESC, c.id DESC
		LIMIT $2
	`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (storedConversation, error) {
		var s storedConversation
		var lmID, lmSender, lmBody *string
		var lmAt *time.Time
		err := row.Scan(&s.ID, &s.MatchID, &s.MatchedAt, &s.PeerUserID, &s.SortAt,
			&lmID, &lmSender, &lmBody, &lmAt, &s.UnreadCount, &s.PeerLastReadAt)
		if err == nil && lmID != nil {
			s.LastMessage = &Message{ID: *lmID, ConversationID: s.ID, SenderUserID: *lmSender, Body: *lmBody, CreatedAt: *lmAt}
		}
		return s, err
	})
}

func (r *PGRepository) ListMessages(ctx context.Context, userID, conversationID string, before *httpx.Cursor, limit int) ([]Message, *time.Time, error) {
	var hiddenAt, peerReadAt *time.Time
	err := r.db.QueryRow(ctx, `
		SELECT me.hidden_at, peer.last_read_at
		FROM conversations c
		JOIN conversation_participants me ON me.conversation_id = c.id AND me.user_id = $1
		JOIN conversation_participants peer ON peer.conversation_id = c.id AND peer.user_id <> $1
		WHERE c.id = $2 AND `+accessPredicate, userID, conversationID).Scan(&hiddenAt, &peerReadAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, errRepoNotFound
	}
	if err != nil {
		return nil, nil, err
	}

	args := []any{conversationID, limit, hiddenAt}
	cursorClause := ""
	if before != nil {
		args = append(args, before.At, before.ID)
		cursorClause = ` AND (created_at, id) < ($4, $5::uuid)`
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, conversation_id, sender_user_id, body, created_at
		FROM messages
		WHERE conversation_id = $1
		  AND ($3::timestamptz IS NULL OR created_at > $3)`+cursorClause+`
		ORDER BY created_at DESC, id DESC
		LIMIT $2
	`, args...)
	if err != nil {
		return nil, nil, err
	}
	messages, err := pgx.CollectRows(rows, scanMessage)
	return messages, peerReadAt, err
}

func scanMessage(row pgx.CollectableRow) (Message, error) {
	var m Message
	err := row.Scan(&m.ID, &m.ConversationID, &m.SenderUserID, &m.Body, &m.CreatedAt)
	return m, err
}

// CreateMessage stores a message after re-checking access, bumps the conversation and
// marks it read for the sender. It returns the recipient's user id.
func (r *PGRepository) CreateMessage(ctx context.Context, userID, conversationID, body string) (Message, string, error) {
	var msg Message
	var peerID string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		// Lock the match row: an unmatch/block (which updates it) cannot interleave, and the
		// access check below then sees its committed result.
		if _, err := tx.Exec(ctx, `
			SELECT 1 FROM conversations c JOIN matches m ON m.id = c.match_id
			WHERE c.id = $1 FOR SHARE OF m
		`, conversationID); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `
			SELECT peer.user_id
			FROM conversations c
			JOIN conversation_participants peer ON peer.conversation_id = c.id AND peer.user_id <> $1
			WHERE c.id = $2 AND `+accessPredicate, userID, conversationID).Scan(&peerID)
		if errors.Is(err, pgx.ErrNoRows) {
			return errRepoNotFound
		}
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			INSERT INTO messages (conversation_id, sender_user_id, body) VALUES ($1, $2, $3)
			RETURNING id, conversation_id, sender_user_id, body, created_at
		`, conversationID, userID, body)
		if err != nil {
			return err
		}
		msg, err = pgx.CollectExactlyOneRow(rows, scanMessage)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE conversations SET last_message_at = $2 WHERE id = $1`, conversationID, msg.CreatedAt); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			UPDATE conversation_participants SET last_read_at = $3
			WHERE conversation_id = $1 AND user_id = $2
		`, conversationID, userID, msg.CreatedAt)
		return err
	})
	return msg, peerID, err
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, conversationID string) (time.Time, string, error) {
	var readAt time.Time
	var peerID string
	err := r.db.QueryRow(ctx, `
		WITH target AS (
			SELECT c.id, peer.user_id AS peer_id
			FROM conversations c
			JOIN conversation_participants peer ON peer.conversation_id = c.id AND peer.user_id <> $1
			WHERE c.id = $2 AND `+accessPredicate+`
		)
		UPDATE conversation_participants cp
		SET last_read_at = GREATEST(COALESCE(cp.last_read_at, '-infinity'), NOW())
		FROM target
		WHERE cp.conversation_id = target.id AND cp.user_id = $1
		RETURNING cp.last_read_at, target.peer_id
	`, userID, conversationID).Scan(&readAt, &peerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, "", errRepoNotFound
	}
	return readAt, peerID, err
}

func (r *PGRepository) Hide(ctx context.Context, userID, conversationID string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE conversation_participants SET hidden_at = NOW(), last_read_at = NOW()
		WHERE conversation_id = $2 AND user_id = $1
	`, userID, conversationID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errRepoNotFound
	}
	return nil
}
