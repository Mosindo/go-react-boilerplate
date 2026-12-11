package chat

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoNotFound = errors.New("not found")

type membership struct {
	OtherUserID       string
	OtherReadReceipts bool
	OwnReadReceipts   bool
}

type Repository interface {
	Membership(ctx context.Context, matchID, userID string) (membership, error)
	ListConversations(ctx context.Context, userID string, limit, offset int) ([]conversationRow, error)
	ListMessages(ctx context.Context, matchID, userID, beforeID string, limit int, showReadReceipts bool) ([]Message, error)
	InsertMessage(ctx context.Context, matchID, senderID, body string) (Message, int, error)
	MarkRead(ctx context.Context, matchID, readerID string) (int64, error)
}

type PGRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) *PGRepository {
	return &PGRepository{pool: pool}
}

// Membership is the authorization gate of every conversation operation: it only succeeds when
// userID is one of the two members of the match.
func (r *PGRepository) Membership(ctx context.Context, matchID, userID string) (membership, error) {
	var m membership
	err := r.pool.QueryRow(ctx, `
		SELECT other.id, other_pr.read_receipts, own_pr.read_receipts
		FROM matches mt
		JOIN users other ON other.id = CASE WHEN mt.user_a_id = $2 THEN mt.user_b_id ELSE mt.user_a_id END
		JOIN preferences other_pr ON other_pr.user_id = other.id
		JOIN preferences own_pr ON own_pr.user_id = $2
		WHERE mt.id = $1 AND (mt.user_a_id = $2 OR mt.user_b_id = $2)
		  AND NOT EXISTS (
			SELECT 1 FROM blocks b
			WHERE (b.blocker_id = mt.user_a_id AND b.blocked_id = mt.user_b_id)
			   OR (b.blocker_id = mt.user_b_id AND b.blocked_id = mt.user_a_id)
		  )
	`, matchID, userID).Scan(&m.OtherUserID, &m.OtherReadReceipts, &m.OwnReadReceipts)
	if errors.Is(err, pgx.ErrNoRows) {
		return membership{}, errRepoNotFound
	}
	return m, err
}

func (r *PGRepository) ListConversations(ctx context.Context, userID string, limit, offset int) ([]conversationRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT m.id, m.created_at, m.other_id,
		       lm.id, lm.sender_id, lm.body, lm.created_at,
		       CASE WHEN lm.sender_id = $1 AND NOT opr.read_receipts THEN NULL ELSE lm.read_at END,
		       (SELECT COUNT(*) FROM messages x WHERE x.match_id = m.id AND x.sender_id <> $1 AND x.read_at IS NULL)
		FROM (
			SELECT id, created_at, last_message_at,
			       CASE WHEN user_a_id = $1 THEN user_b_id ELSE user_a_id END AS other_id
			FROM matches
			WHERE user_a_id = $1 OR user_b_id = $1
		) m
		JOIN preferences opr ON opr.user_id = m.other_id
		LEFT JOIN LATERAL (
			SELECT id, sender_id, body, created_at, read_at
			FROM messages
			WHERE match_id = m.id
			ORDER BY created_at DESC, id DESC
			LIMIT 1
		) lm ON TRUE
		ORDER BY COALESCE(m.last_message_at, m.created_at) DESC, m.id
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (conversationRow, error) {
		var c conversationRow
		var msgID, senderID, body *string
		var createdAt *time.Time
		var msg Message
		err := row.Scan(&c.MatchID, &c.MatchedAt, &c.OtherUserID, &msgID, &senderID, &body, &createdAt, &msg.ReadAt, &c.UnreadCount)
		if err != nil {
			return c, err
		}
		if msgID != nil && createdAt != nil {
			msg.ID, msg.SenderID, msg.Body, msg.MatchID, msg.CreatedAt = *msgID, *senderID, *body, c.MatchID, *createdAt
			c.LastMessage = &msg
		}
		return c, nil
	})
}

// ListMessages pages backwards with a keyset cursor (created_at, id) and returns oldest first.
func (r *PGRepository) ListMessages(ctx context.Context, matchID, userID, beforeID string, limit int, showReadReceipts bool) ([]Message, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, match_id, sender_id, body, created_at,
		       CASE WHEN sender_id = $2 AND NOT $5 THEN NULL ELSE read_at END
		FROM messages
		WHERE match_id = $1
		  AND ($3 = '' OR (created_at, id) < (SELECT created_at, id FROM messages WHERE id = NULLIF($3, '')::uuid AND match_id = $1))
		ORDER BY created_at DESC, id DESC
		LIMIT $4
	`, matchID, userID, beforeID, limit, showReadReceipts)
	if err != nil {
		return nil, err
	}
	msgs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Message, error) {
		var m Message
		err := row.Scan(&m.ID, &m.MatchID, &m.SenderID, &m.Body, &m.CreatedAt, &m.ReadAt)
		return m, err
	})
	if err != nil {
		return nil, err
	}
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	return msgs, nil
}

// InsertMessage stores the message, bumps the conversation and returns how many messages from
// the sender are still unread by the recipient (1 means this is the first of a new streak).
func (r *PGRepository) InsertMessage(ctx context.Context, matchID, senderID, body string) (Message, int, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Message{}, 0, err
	}
	defer tx.Rollback(ctx)

	var m Message
	err = tx.QueryRow(ctx, `
		INSERT INTO messages (match_id, sender_id, body) VALUES ($1, $2, $3)
		RETURNING id, match_id, sender_id, body, created_at, read_at
	`, matchID, senderID, body).Scan(&m.ID, &m.MatchID, &m.SenderID, &m.Body, &m.CreatedAt, &m.ReadAt)
	if err != nil {
		return Message{}, 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE matches SET last_message_at = $2 WHERE id = $1`, matchID, m.CreatedAt); err != nil {
		return Message{}, 0, err
	}
	var unread int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM messages WHERE match_id = $1 AND sender_id = $2 AND read_at IS NULL
	`, matchID, senderID).Scan(&unread); err != nil {
		return Message{}, 0, err
	}
	return m, unread, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, matchID, readerID string) (int64, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE messages SET read_at = NOW()
		WHERE match_id = $1 AND sender_id <> $2 AND read_at IS NULL
	`, matchID, readerID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
