package matches

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound     = errors.New("match not found")
	ErrEmptyMessage = errors.New("message is empty")
	ErrTooLong      = errors.New("message too long")
)

type Repository interface {
	List(ctx context.Context, userID string, before *time.Time, limit int) ([]matchRow, error)
	Get(ctx context.Context, matchID, userID string) (matchRow, error)
	Messages(ctx context.Context, matchID string, beforeID *string, limit int) ([]Message, error)
	InsertMessage(ctx context.Context, matchID, senderID, body string) (Message, string, error)
	MarkRead(ctx context.Context, matchID, userID string) (time.Time, string, error)
	Delete(ctx context.Context, matchID, userID string) (string, error)
	UnreadTotal(ctx context.Context, userID string) (int, error)
}

type PGRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) *PGRepository {
	return &PGRepository{pool: pool}
}

// Every query filters on membership ($userID is user_a or user_b): a member
// can never read or act on a conversation they do not belong to.
const matchSelect = `
	SELECT m.id,
	       CASE WHEN m.user_a_id = $1 THEN m.user_b_id ELSE m.user_a_id END AS other_id,
	       m.created_at,
	       COALESCE(m.last_message_at, m.created_at) AS activity,
	       CASE WHEN m.user_a_id = $1 THEN m.user_b_last_read_at ELSE m.user_a_last_read_at END AS other_read,
	       lm.id, lm.sender_id, lm.body, lm.created_at,
	       (
		SELECT COUNT(*) FROM messages um
		WHERE um.match_id = m.id AND um.sender_id <> $1
		  AND um.created_at > COALESCE(CASE WHEN m.user_a_id = $1 THEN m.user_a_last_read_at ELSE m.user_b_last_read_at END, '-infinity')
	       ) AS unread
	FROM matches m
	LEFT JOIN LATERAL (
		SELECT id, sender_id, body, created_at FROM messages
		WHERE match_id = m.id ORDER BY created_at DESC, id DESC LIMIT 1
	) lm ON TRUE
`

func scanMatch(row pgx.Row) (matchRow, error) {
	var m matchRow
	var lmID, lmSender, lmBody *string
	var lmAt *time.Time
	if err := row.Scan(&m.ID, &m.OtherID, &m.CreatedAt, &m.Activity, &m.OtherLastReadAt,
		&lmID, &lmSender, &lmBody, &lmAt, &m.UnreadCount); err != nil {
		return matchRow{}, err
	}
	if lmID != nil {
		m.LastMessage = &Message{ID: *lmID, MatchID: m.ID, SenderID: *lmSender, Body: *lmBody, CreatedAt: *lmAt}
	}
	return m, nil
}

func (r *PGRepository) List(ctx context.Context, userID string, before *time.Time, limit int) ([]matchRow, error) {
	rows, err := r.pool.Query(ctx, matchSelect+`
		WHERE (m.user_a_id = $1 OR m.user_b_id = $1)
		  AND ($2::timestamptz IS NULL OR COALESCE(m.last_message_at, m.created_at) < $2)
		ORDER BY activity DESC, m.id DESC
		LIMIT $3
	`, userID, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]matchRow, 0, limit)
	for rows.Next() {
		m, err := scanMatch(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *PGRepository) Get(ctx context.Context, matchID, userID string) (matchRow, error) {
	m, err := scanMatch(r.pool.QueryRow(ctx, matchSelect+`
		WHERE m.id = $2 AND (m.user_a_id = $1 OR m.user_b_id = $1)
	`, userID, matchID))
	if errors.Is(err, pgx.ErrNoRows) {
		return matchRow{}, ErrNotFound
	}
	return m, err
}

func (r *PGRepository) Messages(ctx context.Context, matchID string, beforeID *string, limit int) ([]Message, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, match_id, sender_id, body, created_at
		FROM messages m
		WHERE m.match_id = $1
		  AND ($2::uuid IS NULL OR (m.created_at, m.id) < (
			SELECT c.created_at, c.id FROM messages c WHERE c.id = $2 AND c.match_id = $1
		  ))
		ORDER BY m.created_at DESC, m.id DESC
		LIMIT $3
	`, matchID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Message, 0, limit)
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.MatchID, &m.SenderID, &m.Body, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// InsertMessage stores a message if senderID belongs to the match and
// returns it with the recipient id. Sending also marks the conversation as
// read for the sender.
func (r *PGRepository) InsertMessage(ctx context.Context, matchID, senderID, body string) (Message, string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Message{}, "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var otherID string
	err = tx.QueryRow(ctx, `
		SELECT CASE WHEN user_a_id = $2 THEN user_b_id ELSE user_a_id END
		FROM matches WHERE id = $1 AND (user_a_id = $2 OR user_b_id = $2)
		FOR UPDATE
	`, matchID, senderID).Scan(&otherID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, "", ErrNotFound
	}
	if err != nil {
		return Message{}, "", err
	}

	var m Message
	if err := tx.QueryRow(ctx, `
		INSERT INTO messages (match_id, sender_id, body) VALUES ($1, $2, $3)
		RETURNING id, match_id, sender_id, body, created_at
	`, matchID, senderID, body).Scan(&m.ID, &m.MatchID, &m.SenderID, &m.Body, &m.CreatedAt); err != nil {
		return Message{}, "", err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE matches
		SET last_message_at = $3,
		    user_a_last_read_at = CASE WHEN user_a_id = $2 THEN $3 ELSE user_a_last_read_at END,
		    user_b_last_read_at = CASE WHEN user_b_id = $2 THEN $3 ELSE user_b_last_read_at END
		WHERE id = $1
	`, matchID, senderID, m.CreatedAt); err != nil {
		return Message{}, "", err
	}
	return m, otherID, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, matchID, userID string) (time.Time, string, error) {
	var readAt time.Time
	var otherID string
	err := r.pool.QueryRow(ctx, `
		UPDATE matches
		SET user_a_last_read_at = CASE WHEN user_a_id = $2 THEN clock_timestamp() ELSE user_a_last_read_at END,
		    user_b_last_read_at = CASE WHEN user_b_id = $2 THEN clock_timestamp() ELSE user_b_last_read_at END
		WHERE id = $1 AND (user_a_id = $2 OR user_b_id = $2)
		RETURNING CASE WHEN user_a_id = $2 THEN user_a_last_read_at ELSE user_b_last_read_at END,
		          CASE WHEN user_a_id = $2 THEN user_b_id ELSE user_a_id END
	`, matchID, userID).Scan(&readAt, &otherID)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, "", ErrNotFound
	}
	return readAt, otherID, err
}

func (r *PGRepository) Delete(ctx context.Context, matchID, userID string) (string, error) {
	var otherID string
	err := r.pool.QueryRow(ctx, `
		DELETE FROM matches
		WHERE id = $1 AND (user_a_id = $2 OR user_b_id = $2)
		RETURNING CASE WHEN user_a_id = $2 THEN user_b_id ELSE user_a_id END
	`, matchID, userID).Scan(&otherID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return otherID, err
}

func (r *PGRepository) UnreadTotal(ctx context.Context, userID string) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM matches m
		JOIN messages msg ON msg.match_id = m.id
		WHERE (m.user_a_id = $1 OR m.user_b_id = $1)
		  AND msg.sender_id <> $1
		  AND msg.created_at > COALESCE(CASE WHEN m.user_a_id = $1 THEN m.user_a_last_read_at ELSE m.user_b_last_read_at END, '-infinity')
	`, userID).Scan(&count)
	return count, err
}
