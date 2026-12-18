package chat

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotAllowed hides whether a member exists: chatting requires an active
// match and no block in either direction.
var ErrNotAllowed = errors.New("conversation not available")

type Repository interface {
	ListConversations(ctx context.Context, userID string, limit, offset int) ([]storedConversation, error)
	TotalUnread(ctx context.Context, userID string) (int, error)
	ConversationID(ctx context.Context, userID, otherID string) (string, error)
	ListMessages(ctx context.Context, conversationID, userID string, before *time.Time, limit int) ([]Message, error)
	LastReadAt(ctx context.Context, conversationID, userID string) (*time.Time, error)
	CreateMessage(ctx context.Context, conversationID, senderID, recipientID, content string) (Message, error)
	MarkRead(ctx context.Context, conversationID, userID string) (time.Time, error)
	Clear(ctx context.Context, conversationID, userID string) error
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

// ListConversations returns active matches with their last visible message and
// unread count in a single query (no N+1).
func (r *PGRepository) ListConversations(ctx context.Context, userID string, limit, offset int) ([]storedConversation, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT m.id, other.id, p.first_name, ph.id, m.created_at,
		       lm.id, lm.sender_user_id, lm.content, lm.created_at,
		       COALESCE((
		         SELECT COUNT(*)
		         FROM messages x
		         WHERE x.conversation_id = m.conversation_id
		           AND x.sender_user_id <> $1
		           AND x.created_at > COALESCE(GREATEST(self.last_read_at, self.cleared_at), '-infinity'::timestamptz)
		       ), 0)
		FROM matches m
		CROSS JOIN LATERAL (
		  SELECT CASE WHEN m.user_a_id = $1 THEN m.user_b_id ELSE m.user_a_id END AS id
		) other
		JOIN profiles p ON p.user_id = other.id
		LEFT JOIN conversation_participants self
		  ON self.conversation_id = m.conversation_id AND self.user_id = $1
		LEFT JOIN LATERAL (
		  SELECT id FROM photos WHERE user_id = other.id ORDER BY position LIMIT 1
		) ph ON TRUE
		LEFT JOIN LATERAL (
		  SELECT id, sender_user_id, content, created_at
		  FROM messages
		  WHERE conversation_id = m.conversation_id
		    AND created_at > COALESCE(self.cleared_at, '-infinity'::timestamptz)
		  ORDER BY created_at DESC, id DESC
		  LIMIT 1
		) lm ON TRUE
		WHERE (m.user_a_id = $1 OR m.user_b_id = $1)
		  AND m.ended_at IS NULL
		ORDER BY COALESCE(lm.created_at, m.created_at) DESC, m.id DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]storedConversation, 0, limit)
	for rows.Next() {
		var c storedConversation
		var lmID, lmSender, lmContent *string
		var lmCreated *time.Time
		if err := rows.Scan(&c.MatchID, &c.User.UserID, &c.User.FirstName, &c.PrimaryPhotoID, &c.MatchedAt,
			&lmID, &lmSender, &lmContent, &lmCreated, &c.UnreadCount); err != nil {
			return nil, err
		}
		if lmID != nil && lmSender != nil && lmContent != nil && lmCreated != nil {
			c.LastMessage = &LastMessage{ID: *lmID, SenderUserID: *lmSender, Content: *lmContent, CreatedAt: *lmCreated}
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (r *PGRepository) TotalUnread(ctx context.Context, userID string) (int, error) {
	var total int
	err := r.dbPool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM matches m
		JOIN conversation_participants self
		  ON self.conversation_id = m.conversation_id AND self.user_id = $1
		JOIN messages x
		  ON x.conversation_id = m.conversation_id
		 AND x.sender_user_id <> $1
		 AND x.created_at > COALESCE(GREATEST(self.last_read_at, self.cleared_at), '-infinity'::timestamptz)
		WHERE (m.user_a_id = $1 OR m.user_b_id = $1)
		  AND m.ended_at IS NULL
	`, userID).Scan(&total)
	return total, err
}

func (r *PGRepository) ConversationID(ctx context.Context, userID, otherID string) (string, error) {
	var conversationID *string
	err := r.dbPool.QueryRow(ctx, `
		SELECT m.conversation_id
		FROM matches m
		WHERE m.user_a_id = LEAST($1::uuid, $2::uuid)
		  AND m.user_b_id = GREATEST($1::uuid, $2::uuid)
		  AND m.ended_at IS NULL
		  AND NOT EXISTS (
		    SELECT 1 FROM blocks b
		    WHERE (b.blocker_id = $1 AND b.blocked_id = $2)
		       OR (b.blocker_id = $2 AND b.blocked_id = $1)
		  )
	`, userID, otherID).Scan(&conversationID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && conversationID == nil) {
		return "", ErrNotAllowed
	}
	if err != nil {
		return "", err
	}
	return *conversationID, nil
}

func (r *PGRepository) ListMessages(ctx context.Context, conversationID, userID string, before *time.Time, limit int) ([]Message, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT msg.id, msg.sender_user_id, msg.content, msg.created_at
		FROM messages msg
		JOIN conversation_participants self
		  ON self.conversation_id = msg.conversation_id AND self.user_id = $2
		WHERE msg.conversation_id = $1
		  AND msg.created_at > COALESCE(self.cleared_at, '-infinity'::timestamptz)
		  AND ($3::timestamptz IS NULL OR msg.created_at < $3)
		ORDER BY msg.created_at DESC, msg.id DESC
		LIMIT $4
	`, conversationID, userID, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Message, 0, limit)
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.SenderUserID, &m.Content, &m.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (r *PGRepository) LastReadAt(ctx context.Context, conversationID, userID string) (*time.Time, error) {
	var readAt *time.Time
	err := r.dbPool.QueryRow(ctx, `
		SELECT last_read_at FROM conversation_participants WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, userID).Scan(&readAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return readAt, err
}

func (r *PGRepository) CreateMessage(ctx context.Context, conversationID, senderID, recipientID, content string) (Message, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return Message{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var m Message
	if err := tx.QueryRow(ctx, `
		INSERT INTO messages (conversation_id, sender_user_id, recipient_user_id, content)
		VALUES ($1, $2, $3, $4)
		RETURNING id, sender_user_id, content, created_at
	`, conversationID, senderID, recipientID, content).Scan(&m.ID, &m.SenderUserID, &m.Content, &m.CreatedAt); err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE conversations SET updated_at = NOW() WHERE id = $1`, conversationID); err != nil {
		return Message{}, err
	}
	// Sending a message implies having read the conversation.
	if _, err := tx.Exec(ctx, `
		UPDATE conversation_participants SET last_read_at = $3
		WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, senderID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET last_active_at = NOW() WHERE id = $1`, senderID); err != nil {
		return Message{}, err
	}
	return m, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, conversationID, userID string) (time.Time, error) {
	var readAt time.Time
	err := r.dbPool.QueryRow(ctx, `
		UPDATE conversation_participants
		SET last_read_at = NOW()
		WHERE conversation_id = $1 AND user_id = $2
		RETURNING last_read_at
	`, conversationID, userID).Scan(&readAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, ErrNotAllowed
	}
	return readAt, err
}

func (r *PGRepository) Clear(ctx context.Context, conversationID, userID string) error {
	tag, err := r.dbPool.Exec(ctx, `
		UPDATE conversation_participants
		SET cleared_at = NOW(), last_read_at = NOW()
		WHERE conversation_id = $1 AND user_id = $2
	`, conversationID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotAllowed
	}
	return nil
}
