package chat

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Membership(ctx context.Context, userID, matchID string) (Membership, error)
	ListMessages(ctx context.Context, matchID string, after *time.Time, beforeID string, limit int) ([]Message, error)
	CreateMessage(ctx context.Context, matchID, senderID, body string) (Message, bool, error)
	MarkRead(ctx context.Context, userID, matchID string) (time.Time, error)
	Hide(ctx context.Context, userID, matchID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// Membership is the authorization gate of every chat operation: a user can
// only touch a conversation they are a member of.
func (r *PGRepository) Membership(ctx context.Context, userID, matchID string) (Membership, error) {
	var m Membership
	err := r.db.QueryRow(ctx, `
		SELECT me.match_id, other.user_id, me.hidden_at, other.last_read_at
		FROM match_members me
		JOIN match_members other ON other.match_id = me.match_id AND other.user_id <> me.user_id
		WHERE me.match_id = $1 AND me.user_id = $2
	`, matchID, userID).Scan(&m.MatchID, &m.OtherUserID, &m.HiddenAt, &m.OtherLastReadAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Membership{}, ErrConversationNotFound
	}
	return m, err
}

func (r *PGRepository) ListMessages(ctx context.Context, matchID string, after *time.Time, beforeID string, limit int) ([]Message, error) {
	if beforeID != "" {
		var exists bool
		if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM messages WHERE id = $1 AND match_id = $2)`, beforeID, matchID).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrInvalidCursor
		}
	}
	rows, err := r.db.Query(ctx, `
		SELECT m.id, m.match_id, m.sender_id, m.body, m.created_at
		FROM messages m
		WHERE m.match_id = $1
		  AND ($2::timestamptz IS NULL OR m.created_at > $2)
		  AND (
			$3::uuid IS NULL
			OR (m.created_at, m.id) < (SELECT c.created_at, c.id FROM messages c WHERE c.id = $3 AND c.match_id = $1)
		  )
		ORDER BY m.created_at DESC, m.id DESC
		LIMIT $4
	`, matchID, after, nullableUUID(beforeID), limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Message, error) {
		var m Message
		err := row.Scan(&m.ID, &m.MatchID, &m.SenderID, &m.Body, &m.CreatedAt)
		return m, err
	})
}

// CreateMessage inserts the message, bumps the conversation, marks it read
// for the sender (a hidden conversation reappears through last_message_at).
// It also reports whether this is
// the first unread message for the recipient (used to avoid notification
// spam).
func (r *PGRepository) CreateMessage(ctx context.Context, matchID, senderID, body string) (Message, bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Message{}, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var firstUnread bool
	err = tx.QueryRow(ctx, `
		SELECT NOT EXISTS (
			SELECT 1 FROM messages x
			JOIN match_members other ON other.match_id = x.match_id AND other.user_id <> $2
			WHERE x.match_id = $1 AND x.sender_id = $2
			  AND x.created_at > COALESCE(other.last_read_at, '-infinity'::timestamptz)
		)
	`, matchID, senderID).Scan(&firstUnread)
	if err != nil {
		return Message{}, false, err
	}

	var m Message
	err = tx.QueryRow(ctx, `
		INSERT INTO messages (match_id, sender_id, body)
		VALUES ($1, $2, $3)
		RETURNING id, match_id, sender_id, body, created_at
	`, matchID, senderID, body).Scan(&m.ID, &m.MatchID, &m.SenderID, &m.Body, &m.CreatedAt)
	if err != nil {
		return Message{}, false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE matches SET last_message_at = $2 WHERE id = $1`, matchID, m.CreatedAt); err != nil {
		return Message{}, false, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE match_members
		SET last_read_at = CASE WHEN user_id = $2 THEN $3 ELSE last_read_at END
		WHERE match_id = $1
	`, matchID, senderID, m.CreatedAt); err != nil {
		return Message{}, false, err
	}
	return m, firstUnread, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, matchID string) (time.Time, error) {
	var readAt time.Time
	err := r.db.QueryRow(ctx, `
		UPDATE match_members SET last_read_at = clock_timestamp()
		WHERE match_id = $1 AND user_id = $2
		RETURNING last_read_at
	`, matchID, userID).Scan(&readAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, ErrConversationNotFound
	}
	return readAt, err
}

func (r *PGRepository) Hide(ctx context.Context, userID, matchID string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE match_members SET hidden_at = clock_timestamp(), last_read_at = clock_timestamp()
		WHERE match_id = $1 AND user_id = $2
	`, matchID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrConversationNotFound
	}
	return nil
}

func nullableUUID(v string) any {
	if v == "" {
		return nil
	}
	return v
}
