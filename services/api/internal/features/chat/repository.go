package chat

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoNotFound = errors.New("match not found")

type Repository interface {
	ListMatches(ctx context.Context, userID string, before *time.Time, beforeID string, limit int) ([]matchRow, error)
	Membership(ctx context.Context, matchID, userID string) (membership, error)
	ListMessages(ctx context.Context, matchID string, beforeID string, limit int) ([]Message, error)
	InsertMessage(ctx context.Context, matchID, senderID, body string) (Message, error)
	MarkRead(ctx context.Context, matchID, userID string) (time.Time, error)
	EndMatch(ctx context.Context, matchID, userID string) (otherUserID string, err error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// ListMatches returns the viewer's active matches ordered by latest activity,
// each with its last message and unread count, in a single query.
func (r *PGRepository) ListMatches(ctx context.Context, userID string, before *time.Time, beforeID string, limit int) ([]matchRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT m.id,
		       CASE WHEN m.user_low_id = $1 THEN m.user_high_id ELSE m.user_low_id END,
		       m.created_at,
		       COALESCE(m.last_message_at, m.created_at) AS activity_at,
		       lm.id, lm.sender_id, lm.body, lm.created_at,
		       (
		         SELECT COUNT(*) FROM messages um
		         WHERE um.match_id = m.id AND um.sender_id <> $1
		           AND um.created_at > COALESCE(mm.last_read_at, '-infinity'::timestamptz)
		       )::int
		FROM match_members mm
		JOIN matches m ON m.id = mm.match_id AND m.ended_at IS NULL
		LEFT JOIN LATERAL (
			SELECT id, sender_id, body, created_at FROM messages
			WHERE match_id = m.id ORDER BY created_at DESC, id DESC LIMIT 1
		) lm ON TRUE
		WHERE mm.user_id = $1
		  AND ($2::timestamptz IS NULL OR (COALESCE(m.last_message_at, m.created_at), m.id) < ($2, $3::uuid))
		ORDER BY activity_at DESC, m.id DESC
		LIMIT $4
	`, userID, before, nullUUID(beforeID), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []matchRow{}
	for rows.Next() {
		var row matchRow
		var lmID, lmSender, lmBody *string
		var lmCreated *time.Time
		if err := rows.Scan(&row.ID, &row.OtherUserID, &row.CreatedAt, &row.ActivityAt, &lmID, &lmSender, &lmBody, &lmCreated, &row.UnreadCount); err != nil {
			return nil, err
		}
		if lmID != nil {
			row.LastMessage = &Message{ID: *lmID, MatchID: row.ID, SenderID: *lmSender, Body: *lmBody, CreatedAt: *lmCreated}
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// Membership returns the match only if userID belongs to it and it is active.
func (r *PGRepository) Membership(ctx context.Context, matchID, userID string) (membership, error) {
	var m membership
	err := r.db.QueryRow(ctx, `
		SELECT m.id, other.user_id, m.created_at, other.last_read_at
		FROM matches m
		JOIN match_members me ON me.match_id = m.id AND me.user_id = $2
		JOIN match_members other ON other.match_id = m.id AND other.user_id <> $2
		WHERE m.id = $1 AND m.ended_at IS NULL
	`, matchID, userID).Scan(&m.MatchID, &m.OtherUserID, &m.CreatedAt, &m.OtherLastReadAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return membership{}, errRepoNotFound
	}
	return m, err
}

func (r *PGRepository) ListMessages(ctx context.Context, matchID, beforeID string, limit int) ([]Message, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, match_id, sender_id, body, created_at
		FROM messages
		WHERE match_id = $1
		  AND ($2::uuid IS NULL OR (created_at, id) < (
		        SELECT created_at, id FROM messages WHERE id = $2 AND match_id = $1
		  ))
		ORDER BY created_at DESC, id DESC
		LIMIT $3
	`, matchID, nullUUID(beforeID), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Message{}
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.MatchID, &m.SenderID, &m.Body, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// InsertMessage writes a message only if the sender is a member of an active
// match; it also advances the conversation activity and the sender's read mark.
func (r *PGRepository) InsertMessage(ctx context.Context, matchID, senderID, body string) (Message, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Message{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var m Message
	err = tx.QueryRow(ctx, `
		INSERT INTO messages (match_id, sender_id, body)
		SELECT m.id, $2, $3
		FROM matches m
		JOIN match_members mm ON mm.match_id = m.id AND mm.user_id = $2
		WHERE m.id = $1 AND m.ended_at IS NULL
		RETURNING id, match_id, sender_id, body, created_at
	`, matchID, senderID, body).Scan(&m.ID, &m.MatchID, &m.SenderID, &m.Body, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Message{}, errRepoNotFound
		}
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE matches SET last_message_at = $2 WHERE id = $1`, matchID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE match_members SET last_read_at = GREATEST(COALESCE(last_read_at, $3), $3)
		WHERE match_id = $1 AND user_id = $2
	`, matchID, senderID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	return m, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, matchID, userID string) (time.Time, error) {
	var readAt time.Time
	err := r.db.QueryRow(ctx, `
		UPDATE match_members mm
		SET last_read_at = GREATEST(COALESCE(mm.last_read_at, '-infinity'::timestamptz), clock_timestamp())
		FROM matches m
		WHERE mm.match_id = $1 AND mm.user_id = $2 AND m.id = mm.match_id AND m.ended_at IS NULL
		RETURNING mm.last_read_at
	`, matchID, userID).Scan(&readAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, errRepoNotFound
	}
	return readAt, err
}

func (r *PGRepository) EndMatch(ctx context.Context, matchID, userID string) (string, error) {
	var other string
	err := r.db.QueryRow(ctx, `
		UPDATE matches m SET ended_at = NOW()
		FROM match_members me
		WHERE m.id = $1 AND m.ended_at IS NULL AND me.match_id = m.id AND me.user_id = $2
		RETURNING CASE WHEN m.user_low_id = $2 THEN m.user_high_id ELSE m.user_low_id END
	`, matchID, userID).Scan(&other)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errRepoNotFound
	}
	return other, err
}

func nullUUID(id string) any {
	if id == "" {
		return nil
	}
	return id
}
