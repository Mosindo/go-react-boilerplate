package chat

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("conversation not found")

type Repository interface {
	Participation(ctx context.Context, conversationID, userID string) (participation, error)
	ListConversations(ctx context.Context, userID string, limit int, cursor *httpx.Cursor) ([]summaryRow, error)
	GetConversation(ctx context.Context, conversationID, userID string) (summaryRow, error)
	ListMessages(ctx context.Context, conversationID string, after *time.Time, limit int, cursor *httpx.Cursor) ([]Message, error)
	OtherLastReadAt(ctx context.Context, conversationID, userID string) (*time.Time, error)
	CreateMessage(ctx context.Context, conversationID, senderID, body string) (Message, error)
	MarkRead(ctx context.Context, conversationID, userID string) (time.Time, error)
	Hide(ctx context.Context, conversationID, userID string) error
	Unmatch(ctx context.Context, matchID, userID string) (conversationID, otherUserID string, err error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) Participation(ctx context.Context, conversationID, userID string) (participation, error) {
	var p participation
	err := r.db.QueryRow(ctx, `
		SELECT o.user_id, me.hidden_at
		FROM conversation_participants me
		JOIN conversation_participants o ON o.conversation_id = me.conversation_id AND o.user_id <> me.user_id
		WHERE me.conversation_id = $1 AND me.user_id = $2
	`, conversationID, userID).Scan(&p.OtherUserID, &p.HiddenAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return participation{}, ErrNotFound
	}
	return p, err
}

const summarySelect = `
	SELECT c.id, c.match_id, m.created_at, o.user_id, COALESCE(p.first_name, ''), p.birthdate, ph.storage_key,
	       lm.id, lm.sender_id, lm.body, lm.created_at,
	       (SELECT COUNT(*) FROM messages mm
	         WHERE mm.conversation_id = c.id AND mm.sender_id <> me.user_id
	           AND mm.created_at > COALESCE(me.last_read_at, '-infinity')
	           AND mm.created_at > COALESCE(me.hidden_at, '-infinity'))::int,
	       COALESCE(c.last_message_at, c.created_at)
	FROM conversation_participants me
	JOIN conversations c ON c.id = me.conversation_id
	JOIN matches m ON m.id = c.match_id
	JOIN conversation_participants o ON o.conversation_id = c.id AND o.user_id <> me.user_id
	LEFT JOIN profiles p ON p.user_id = o.user_id
	LEFT JOIN LATERAL (
		SELECT storage_key FROM photos WHERE user_id = o.user_id ORDER BY position LIMIT 1
	) ph ON TRUE
	LEFT JOIN LATERAL (
		SELECT id, sender_id, body, created_at FROM messages
		WHERE conversation_id = c.id AND created_at > COALESCE(me.hidden_at, '-infinity')
		ORDER BY created_at DESC, id DESC
		LIMIT 1
	) lm ON TRUE
`

func scanSummary(row pgx.Row) (summaryRow, error) {
	var s summaryRow
	var msgID, msgSender, msgBody *string
	var msgAt *time.Time
	err := row.Scan(&s.ID, &s.MatchID, &s.MatchedAt, &s.OtherUserID, &s.OtherFirstName, &s.OtherBirthdate, &s.OtherPhotoKey,
		&msgID, &msgSender, &msgBody, &msgAt, &s.UnreadCount, &s.SortAt)
	if err != nil {
		return summaryRow{}, err
	}
	if msgID != nil {
		s.LastMessage = &Message{ID: *msgID, ConversationID: s.ID, SenderID: *msgSender, Body: *msgBody, CreatedAt: *msgAt}
	}
	return s, nil
}

func (r *PGRepository) ListConversations(ctx context.Context, userID string, limit int, cursor *httpx.Cursor) ([]summaryRow, error) {
	var curTime *time.Time
	var curID *string
	if cursor != nil {
		curTime, curID = &cursor.Time, &cursor.ID
	}
	rows, err := r.db.Query(ctx, summarySelect+`
		WHERE me.user_id = $1
		  AND (me.hidden_at IS NULL OR c.last_message_at > me.hidden_at)
		  AND ($2::timestamptz IS NULL OR (COALESCE(c.last_message_at, c.created_at), c.id) < ($2, $3::uuid))
		ORDER BY COALESCE(c.last_message_at, c.created_at) DESC, c.id DESC
		LIMIT $4
	`, userID, curTime, curID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []summaryRow
	for rows.Next() {
		s, err := scanSummary(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *PGRepository) GetConversation(ctx context.Context, conversationID, userID string) (summaryRow, error) {
	s, err := scanSummary(r.db.QueryRow(ctx, summarySelect+`WHERE me.user_id = $1 AND c.id = $2`, userID, conversationID))
	if errors.Is(err, pgx.ErrNoRows) {
		return summaryRow{}, ErrNotFound
	}
	return s, err
}

func (r *PGRepository) ListMessages(ctx context.Context, conversationID string, after *time.Time, limit int, cursor *httpx.Cursor) ([]Message, error) {
	var curTime *time.Time
	var curID *string
	if cursor != nil {
		curTime, curID = &cursor.Time, &cursor.ID
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, conversation_id, sender_id, body, created_at
		FROM messages
		WHERE conversation_id = $1
		  AND ($2::timestamptz IS NULL OR created_at > $2)
		  AND ($3::timestamptz IS NULL OR (created_at, id) < ($3, $4::uuid))
		ORDER BY created_at DESC, id DESC
		LIMIT $5
	`, conversationID, after, curTime, curID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Message, error) {
		var m Message
		err := row.Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.Body, &m.CreatedAt)
		return m, err
	})
}

func (r *PGRepository) OtherLastReadAt(ctx context.Context, conversationID, userID string) (*time.Time, error) {
	var t *time.Time
	err := r.db.QueryRow(ctx, `
		SELECT last_read_at FROM conversation_participants WHERE conversation_id = $1 AND user_id <> $2
	`, conversationID, userID).Scan(&t)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return t, err
}

func (r *PGRepository) CreateMessage(ctx context.Context, conversationID, senderID, body string) (Message, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Message{}, err
	}
	defer tx.Rollback(ctx)
	m := Message{ConversationID: conversationID, SenderID: senderID, Body: body}
	// The participant check is repeated inside the insert so a concurrent
	// unmatch or block cannot let a message slip through.
	err = tx.QueryRow(ctx, `
		INSERT INTO messages (conversation_id, sender_id, body)
		SELECT $1, $2, $3
		WHERE EXISTS (SELECT 1 FROM conversation_participants WHERE conversation_id = $1 AND user_id = $2)
		RETURNING id, created_at
	`, conversationID, senderID, body).Scan(&m.ID, &m.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, ErrNotFound
	}
	if err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE conversations SET last_message_at = $2 WHERE id = $1`, conversationID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE conversation_participants SET last_read_at = $3 WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, senderID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	return m, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, conversationID, userID string) (time.Time, error) {
	var at time.Time
	err := r.db.QueryRow(ctx, `
		UPDATE conversation_participants SET last_read_at = clock_timestamp()
		WHERE conversation_id = $1 AND user_id = $2
		RETURNING last_read_at
	`, conversationID, userID).Scan(&at)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, ErrNotFound
	}
	return at, err
}

func (r *PGRepository) Hide(ctx context.Context, conversationID, userID string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE conversation_participants SET hidden_at = clock_timestamp(), last_read_at = clock_timestamp()
		WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PGRepository) Unmatch(ctx context.Context, matchID, userID string) (string, string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback(ctx)
	var conversationID, otherID string
	err = tx.QueryRow(ctx, `
		SELECT c.id, CASE WHEN m.user_low_id = $2 THEN m.user_high_id ELSE m.user_low_id END
		FROM matches m
		JOIN conversations c ON c.match_id = m.id
		WHERE m.id = $1 AND (m.user_low_id = $2 OR m.user_high_id = $2)
		FOR UPDATE OF m
	`, matchID, userID).Scan(&conversationID, &otherID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrNotFound
	}
	if err != nil {
		return "", "", err
	}
	if err := notifications.DeleteForConversation(ctx, tx, conversationID); err != nil {
		return "", "", err
	}
	// Cascades to the conversation, participants and messages. Swipes are
	// kept so the two people are not suggested to each other again.
	if _, err := tx.Exec(ctx, `DELETE FROM matches WHERE id = $1`, matchID); err != nil {
		return "", "", err
	}
	return conversationID, otherID, tx.Commit(ctx)
}
