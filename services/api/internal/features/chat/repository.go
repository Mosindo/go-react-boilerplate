package chat

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrConversationNotFound = errors.New("conversation not found")
	ErrCursorNotFound       = errors.New("cursor not found")
)

type Repository interface {
	PartnerID(ctx context.Context, userID, matchID string) (string, error)
	ListMessages(ctx context.Context, matchID, beforeID string, limit int) ([]Message, error)
	CreateMessage(ctx context.Context, matchID, senderID, recipientID, body string) (Message, error)
	MarkRead(ctx context.Context, matchID, readerID string, at time.Time) (int64, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// PartnerID returns the other participant when userID belongs to the match.
// Every chat operation goes through this check: users can never read or write
// a conversation they are not part of.
func (r *PGRepository) PartnerID(ctx context.Context, userID, matchID string) (string, error) {
	var partnerID string
	err := r.db.QueryRow(ctx, `
		SELECT CASE WHEN user_a_id = $1 THEN user_b_id ELSE user_a_id END
		FROM matches
		WHERE id = $2 AND (user_a_id = $1 OR user_b_id = $1)
	`, userID, matchID).Scan(&partnerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrConversationNotFound
	}
	return partnerID, err
}

const messageColumns = `id, match_id, sender_id, recipient_id, body, created_at, read_at`

func scanMessage(row pgx.CollectableRow) (Message, error) {
	var m Message
	err := row.Scan(&m.ID, &m.MatchID, &m.SenderID, &m.RecipientID, &m.Body, &m.CreatedAt, &m.ReadAt)
	return m, err
}

// ListMessages returns messages newest first using keyset pagination.
func (r *PGRepository) ListMessages(ctx context.Context, matchID, beforeID string, limit int) ([]Message, error) {
	var rows pgx.Rows
	var err error
	if beforeID == "" {
		rows, err = r.db.Query(ctx, `
			SELECT `+messageColumns+` FROM messages
			WHERE match_id = $1
			ORDER BY created_at DESC, id DESC
			LIMIT $2
		`, matchID, limit)
	} else {
		var exists bool
		if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM messages WHERE id = $1 AND match_id = $2)`, beforeID, matchID).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrCursorNotFound
		}
		rows, err = r.db.Query(ctx, `
			SELECT `+messageColumns+` FROM messages
			WHERE match_id = $1
			  AND (created_at, id) < (SELECT created_at, id FROM messages WHERE id = $3)
			ORDER BY created_at DESC, id DESC
			LIMIT $2
		`, matchID, limit, beforeID)
	}
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanMessage)
}

func (r *PGRepository) CreateMessage(ctx context.Context, matchID, senderID, recipientID, body string) (Message, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Message{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `
		INSERT INTO messages (match_id, sender_id, recipient_id, body)
		VALUES ($1, $2, $3, $4)
		RETURNING `+messageColumns, matchID, senderID, recipientID, body)
	if err != nil {
		return Message{}, err
	}
	msg, err := pgx.CollectExactlyOneRow(rows, scanMessage)
	if err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE matches SET last_activity_at = $2 WHERE id = $1`, matchID, msg.CreatedAt); err != nil {
		return Message{}, err
	}
	return msg, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, matchID, readerID string, at time.Time) (int64, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE messages SET read_at = $3
		WHERE match_id = $1 AND recipient_id = $2 AND read_at IS NULL
	`, matchID, readerID, at)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
