package chat

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/features/notifications"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrMatchNotFound   = errors.New("match not found")
	ErrMessageNotFound = errors.New("message not found")
)

type CreatedMessage struct {
	Message      Message
	RecipientID  string
	Notification *notifications.Notification
}

type Repository interface {
	ListMatches(ctx context.Context, userID string, limit, offset int) ([]matchRow, error)
	GetMatch(ctx context.Context, userID, matchID string) (matchRow, error)
	ListMessages(ctx context.Context, userID, matchID, beforeID string, limit int) ([]Message, bool, error)
	CreateMessage(ctx context.Context, userID, matchID, body, senderName string) (CreatedMessage, error)
	MarkRead(ctx context.Context, userID, matchID string) (string, time.Time, error)
	Hide(ctx context.Context, userID, matchID string) error
	Unmatch(ctx context.Context, userID, matchID string) (string, error)
	FirstName(ctx context.Context, userID string) (string, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

// matchSelect returns one row per match of $1 (the viewer). Hidden
// conversations are skipped until a newer message arrives.
const matchSelect = `
	SELECT m.id, m.created_at, other.id, p.first_name, p.birthdate, other.is_demo,
	       lm.id, lm.sender_id, lm.body, lm.created_at,
	       COALESCE(CASE WHEN lm.sender_id = $1 THEN oc.last_read_at ELSE me.last_read_at END >= lm.created_at, FALSE),
	       (SELECT COUNT(*) FROM messages um
	         WHERE um.match_id = m.id AND um.sender_id <> $1
	           AND um.created_at > GREATEST(COALESCE(me.last_read_at, '-infinity'), COALESCE(me.hidden_at, '-infinity')))
	FROM matches m
	JOIN conversation_members me ON me.match_id = m.id AND me.user_id = $1
	JOIN users other ON other.id = CASE WHEN m.user_low = $1 THEN m.user_high ELSE m.user_low END
	JOIN profiles p ON p.user_id = other.id
	LEFT JOIN conversation_members oc ON oc.match_id = m.id AND oc.user_id = other.id
	LEFT JOIN LATERAL (
		SELECT x.id, x.sender_id, x.body, x.created_at FROM messages x
		WHERE x.match_id = m.id AND (me.hidden_at IS NULL OR x.created_at > me.hidden_at)
		ORDER BY x.created_at DESC, x.id DESC
		LIMIT 1
	) lm ON TRUE
	WHERE (m.user_low = $1 OR m.user_high = $1)`

func scanMatch(row pgx.Row) (matchRow, error) {
	var r matchRow
	var msgID, senderID, body *string
	var msgAt *time.Time
	var read bool
	if err := row.Scan(&r.ID, &r.CreatedAt, &r.OtherID, &r.FirstName, &r.Birthdate, &r.IsDemo,
		&msgID, &senderID, &body, &msgAt, &read, &r.UnreadCount); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return matchRow{}, ErrMatchNotFound
		}
		return matchRow{}, err
	}
	if msgID != nil {
		r.LastMessage = &Message{ID: *msgID, MatchID: r.ID, SenderUserID: *senderID, Body: *body, CreatedAt: *msgAt, Read: read}
	}
	return r, nil
}

func (r *PGRepository) ListMatches(ctx context.Context, userID string, limit, offset int) ([]matchRow, error) {
	rows, err := r.dbPool.Query(ctx, matchSelect+`
		  AND (me.hidden_at IS NULL OR m.last_message_at > me.hidden_at)
		ORDER BY COALESCE(m.last_message_at, m.created_at) DESC, m.id DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (matchRow, error) { return scanMatch(row) })
}

func (r *PGRepository) GetMatch(ctx context.Context, userID, matchID string) (matchRow, error) {
	return scanMatch(r.dbPool.QueryRow(ctx, matchSelect+` AND m.id = $2`, userID, matchID))
}

type membership struct {
	OtherID      string
	HiddenAt     *time.Time
	OtherReadAt  *time.Time
	MyLastReadAt *time.Time
}

func loadMembership(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, userID, matchID string, forUpdate bool) (membership, error) {
	lock := ""
	if forUpdate {
		lock = " FOR UPDATE OF me"
	}
	var m membership
	err := q.QueryRow(ctx, `
		SELECT oc.user_id, me.hidden_at, oc.last_read_at, me.last_read_at
		FROM conversation_members me
		JOIN conversation_members oc ON oc.match_id = me.match_id AND oc.user_id <> me.user_id
		WHERE me.match_id = $2 AND me.user_id = $1`+lock, userID, matchID).Scan(&m.OtherID, &m.HiddenAt, &m.OtherReadAt, &m.MyLastReadAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return membership{}, ErrMatchNotFound
	}
	return m, err
}

func (r *PGRepository) ListMessages(ctx context.Context, userID, matchID, beforeID string, limit int) ([]Message, bool, error) {
	m, err := loadMembership(ctx, r.dbPool, userID, matchID, false)
	if err != nil {
		return nil, false, err
	}
	args := []any{matchID, m.HiddenAt, limit + 1}
	cursor := ""
	if beforeID != "" {
		var at time.Time
		if err := r.dbPool.QueryRow(ctx, `SELECT created_at FROM messages WHERE id = $1 AND match_id = $2`, beforeID, matchID).Scan(&at); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, false, ErrMessageNotFound
			}
			return nil, false, err
		}
		args = append(args, at, beforeID)
		cursor = ` AND (created_at, id) < ($4, $5)`
	}
	rows, err := r.dbPool.Query(ctx, `
		SELECT id, match_id, sender_id, body, created_at FROM messages
		WHERE match_id = $1 AND ($2::timestamptz IS NULL OR created_at > $2)`+cursor+`
		ORDER BY created_at DESC, id DESC
		LIMIT $3
	`, args...)
	if err != nil {
		return nil, false, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Message, error) {
		var msg Message
		err := row.Scan(&msg.ID, &msg.MatchID, &msg.SenderUserID, &msg.Body, &msg.CreatedAt)
		return msg, err
	})
	if err != nil {
		return nil, false, err
	}
	hasMore := len(list) > limit
	if hasMore {
		list = list[:limit]
	}
	// Reverse into chronological order and compute read receipts.
	out := make([]Message, len(list))
	for i, msg := range list {
		readAt := m.OtherReadAt
		if msg.SenderUserID != userID {
			readAt = m.MyLastReadAt
		}
		msg.Read = readAt != nil && !readAt.Before(msg.CreatedAt)
		out[len(list)-1-i] = msg
	}
	return out, hasMore, nil
}

func (r *PGRepository) CreateMessage(ctx context.Context, userID, matchID, body, senderName string) (CreatedMessage, error) {
	var created CreatedMessage
	err := pgx.BeginFunc(ctx, r.dbPool, func(tx pgx.Tx) error {
		m, err := loadMembership(ctx, tx, userID, matchID, true)
		if err != nil {
			return err
		}
		msg := Message{MatchID: matchID, SenderUserID: userID, Body: body}
		if err := tx.QueryRow(ctx, `
			INSERT INTO messages (match_id, sender_id, body) VALUES ($1, $2, $3)
			RETURNING id, created_at
		`, matchID, userID, body).Scan(&msg.ID, &msg.CreatedAt); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE matches SET last_message_at = $2 WHERE id = $1`, matchID, msg.CreatedAt); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE conversation_members SET last_read_at = $3 WHERE match_id = $1 AND user_id = $2
		`, matchID, userID, msg.CreatedAt); err != nil {
			return err
		}
		n, ok, err := notifications.InsertMessageIfNoneUnread(ctx, tx, notifications.New{
			UserID: m.OtherID,
			Type:   notifications.TypeMessage,
			Title:  "New message",
			Body:   senderName + " sent you a message",
			Data:   notifications.Data{MatchID: matchID, UserID: userID},
		})
		if err != nil {
			return err
		}
		if ok {
			created.Notification = &n
		}
		created.Message = msg
		created.RecipientID = m.OtherID
		return nil
	})
	return created, err
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, matchID string) (string, time.Time, error) {
	var otherID string
	var readAt time.Time
	err := pgx.BeginFunc(ctx, r.dbPool, func(tx pgx.Tx) error {
		m, err := loadMembership(ctx, tx, userID, matchID, true)
		if err != nil {
			return err
		}
		otherID = m.OtherID
		if err := tx.QueryRow(ctx, `
			UPDATE conversation_members SET last_read_at = clock_timestamp()
			WHERE match_id = $1 AND user_id = $2
			RETURNING last_read_at
		`, matchID, userID).Scan(&readAt); err != nil {
			return err
		}
		return notifications.MarkMatchRead(ctx, tx, userID, matchID)
	})
	return otherID, readAt, err
}

func (r *PGRepository) Hide(ctx context.Context, userID, matchID string) error {
	tag, err := r.dbPool.Exec(ctx, `
		UPDATE conversation_members SET hidden_at = clock_timestamp(), last_read_at = clock_timestamp()
		WHERE match_id = $1 AND user_id = $2
	`, matchID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrMatchNotFound
	}
	return notifications.MarkMatchRead(ctx, r.dbPool, userID, matchID)
}

// Unmatch deletes the match (messages and members cascade). The swipes stay,
// so neither user is shown to the other again.
func (r *PGRepository) Unmatch(ctx context.Context, userID, matchID string) (string, error) {
	var otherID string
	err := r.dbPool.QueryRow(ctx, `
		DELETE FROM matches WHERE id = $1 AND (user_low = $2 OR user_high = $2)
		RETURNING CASE WHEN user_low = $2 THEN user_high ELSE user_low END
	`, matchID, userID).Scan(&otherID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrMatchNotFound
	}
	return otherID, err
}

func (r *PGRepository) FirstName(ctx context.Context, userID string) (string, error) {
	var name string
	err := r.dbPool.QueryRow(ctx, `SELECT first_name FROM profiles WHERE user_id = $1`, userID).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "Someone", nil
	}
	return name, err
}
