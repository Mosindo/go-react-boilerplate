package chat

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoNotMember = errors.New("not a member of this conversation")

type membership struct {
	OtherUserID string
	ClearedAt   *time.Time
}

type conversationRow struct {
	MatchID         string
	MatchedAt       time.Time
	OtherUserID     string
	OtherLastReadAt *time.Time
	LastMessage     *Message
	UnreadCount     int
}

type Repository interface {
	Membership(ctx context.Context, matchID, userID string) (membership, error)
	Conversations(ctx context.Context, userID string, matchID *string, limit, offset int) ([]conversationRow, error)
	Messages(ctx context.Context, matchID string, after *time.Time, before *time.Time, limit int) ([]Message, error)
	InsertMessage(ctx context.Context, matchID, senderID, body string) (Message, error)
	MarkRead(ctx context.Context, matchID, userID string) (time.Time, error)
	Clear(ctx context.Context, matchID, userID string) error
	DeleteMatch(ctx context.Context, matchID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) Membership(ctx context.Context, matchID, userID string) (membership, error) {
	var m membership
	err := r.db.QueryRow(ctx, `
		SELECT other.user_id, me.cleared_at
		FROM match_members me
		JOIN match_members other ON other.match_id = me.match_id AND other.user_id <> me.user_id
		WHERE me.match_id = $1 AND me.user_id = $2
	`, matchID, userID).Scan(&m.OtherUserID, &m.ClearedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return m, errRepoNotMember
	}
	return m, err
}

func (r *PGRepository) Conversations(ctx context.Context, userID string, matchID *string, limit, offset int) ([]conversationRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT m.id, m.created_at, other.user_id, other.last_read_at,
		       lm.id, lm.sender_id, lm.body, lm.created_at,
		       (SELECT COUNT(*) FROM messages x
		         WHERE x.match_id = m.id AND x.sender_id <> $1
		           AND x.created_at > COALESCE(GREATEST(me.last_read_at, me.cleared_at), '-infinity'::timestamptz))
		FROM match_members me
		JOIN matches m ON m.id = me.match_id
		JOIN match_members other ON other.match_id = m.id AND other.user_id <> $1
		LEFT JOIN LATERAL (
			SELECT id, sender_id, body, created_at FROM messages
			WHERE match_id = m.id AND (me.cleared_at IS NULL OR created_at > me.cleared_at)
			ORDER BY created_at DESC, id DESC
			LIMIT 1
		) lm ON TRUE
		WHERE me.user_id = $1 AND ($2::uuid IS NULL OR m.id = $2)
		ORDER BY COALESCE(m.last_message_at, m.created_at) DESC, m.id
		LIMIT $3 OFFSET $4
	`, userID, matchID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]conversationRow, 0, limit)
	for rows.Next() {
		var c conversationRow
		var msgID, senderID, body *string
		var createdAt *time.Time
		if err := rows.Scan(&c.MatchID, &c.MatchedAt, &c.OtherUserID, &c.OtherLastReadAt, &msgID, &senderID, &body, &createdAt, &c.UnreadCount); err != nil {
			return nil, err
		}
		if msgID != nil {
			c.LastMessage = &Message{ID: *msgID, MatchID: c.MatchID, SenderID: *senderID, Body: *body, CreatedAt: *createdAt}
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Messages returns a page in reverse chronological order.
func (r *PGRepository) Messages(ctx context.Context, matchID string, after *time.Time, before *time.Time, limit int) ([]Message, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, match_id, sender_id, body, created_at
		FROM messages
		WHERE match_id = $1
		  AND ($2::timestamptz IS NULL OR created_at > $2)
		  AND ($3::timestamptz IS NULL OR created_at < $3)
		ORDER BY created_at DESC, id DESC
		LIMIT $4
	`, matchID, after, before, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Message, error) {
		var m Message
		err := row.Scan(&m.ID, &m.MatchID, &m.SenderID, &m.Body, &m.CreatedAt)
		return m, err
	})
}

func (r *PGRepository) InsertMessage(ctx context.Context, matchID, senderID, body string) (Message, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Message{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	var m Message
	if err := tx.QueryRow(ctx, `
		INSERT INTO messages (match_id, sender_id, body) VALUES ($1, $2, $3)
		RETURNING id, match_id, sender_id, body, created_at
	`, matchID, senderID, body).Scan(&m.ID, &m.MatchID, &m.SenderID, &m.Body, &m.CreatedAt); err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE matches SET last_message_at = $2 WHERE id = $1`, matchID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE match_members SET last_read_at = $3 WHERE match_id = $1 AND user_id = $2`, matchID, senderID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	return m, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, matchID, userID string) (time.Time, error) {
	var t time.Time
	err := r.db.QueryRow(ctx, `
		UPDATE match_members SET last_read_at = clock_timestamp()
		WHERE match_id = $1 AND user_id = $2
		RETURNING last_read_at
	`, matchID, userID).Scan(&t)
	return t, err
}

func (r *PGRepository) Clear(ctx context.Context, matchID, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE match_members SET cleared_at = clock_timestamp(), last_read_at = clock_timestamp()
		WHERE match_id = $1 AND user_id = $2
	`, matchID, userID)
	return err
}

func (r *PGRepository) DeleteMatch(ctx context.Context, matchID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM matches WHERE id = $1`, matchID)
	return err
}
