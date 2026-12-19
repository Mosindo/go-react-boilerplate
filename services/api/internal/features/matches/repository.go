package matches

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errNotMember = errors.New("not a member of an active match")

type Repository interface {
	List(ctx context.Context, userID string, limit, offset int) ([]summaryRow, error)
	Membership(ctx context.Context, userID, matchID string) (membership, error)
	Messages(ctx context.Context, matchID string, after *time.Time, before *time.Time, limit int) ([]Message, error)
	InsertMessage(ctx context.Context, matchID, senderID, body string) (Message, error)
	MarkRead(ctx context.Context, userID, matchID string) (time.Time, error)
	Clear(ctx context.Context, userID, matchID string) error
	End(ctx context.Context, userID, matchID string) (string, error)
	FirstName(ctx context.Context, userID string) (string, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) List(ctx context.Context, userID string, limit, offset int) ([]summaryRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT m.id, m.created_at, peer.id, p.first_name, COALESCE(date_part('year', age(p.birthdate))::int, 0), ph.id,
		       lm.body, lm.sender_id, lm.created_at,
		       (SELECT count(*) FROM messages u
		        WHERE u.conversation_id = m.id AND u.sender_id <> $1
		          AND u.created_at > GREATEST(COALESCE(me.last_read_at, '-infinity'), COALESCE(me.cleared_at, '-infinity')))
		FROM matches m
		JOIN conversations c ON c.id = m.id
		JOIN conversation_participants me ON me.conversation_id = m.id AND me.user_id = $1
		CROSS JOIN LATERAL (SELECT CASE WHEN m.user_a_id = $1 THEN m.user_b_id ELSE m.user_a_id END AS id) peer
		JOIN profiles p ON p.user_id = peer.id
		LEFT JOIN LATERAL (
			SELECT id FROM photos WHERE user_id = peer.id ORDER BY position LIMIT 1
		) ph ON TRUE
		LEFT JOIN LATERAL (
			SELECT body, sender_id, created_at FROM messages
			WHERE conversation_id = m.id AND created_at > COALESCE(me.cleared_at, '-infinity')
			ORDER BY created_at DESC, id DESC LIMIT 1
		) lm ON TRUE
		WHERE (m.user_a_id = $1 OR m.user_b_id = $1) AND m.ended_at IS NULL
		ORDER BY COALESCE(c.last_message_at, m.created_at) DESC, m.id
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (summaryRow, error) {
		var s summaryRow
		var body, sender *string
		var at *time.Time
		err := row.Scan(&s.ID, &s.CreatedAt, &s.Peer.UserID, &s.Peer.FirstName, &s.Peer.Age, &s.PhotoID, &body, &sender, &at, &s.UnreadCount)
		if body != nil && sender != nil && at != nil {
			s.LastMessage = &LastMessage{Body: *body, SenderID: *sender, CreatedAt: *at}
		}
		return s, err
	})
}

func (r *PGRepository) Membership(ctx context.Context, userID, matchID string) (membership, error) {
	var m membership
	err := r.db.QueryRow(ctx, `
		SELECT peer.user_id, mt.created_at, me.cleared_at, peer.last_read_at
		FROM matches mt
		JOIN conversation_participants me ON me.conversation_id = mt.id AND me.user_id = $1
		JOIN conversation_participants peer ON peer.conversation_id = mt.id AND peer.user_id <> $1
		WHERE mt.id = $2 AND mt.ended_at IS NULL
	`, userID, matchID).Scan(&m.PeerID, &m.CreatedAt, &m.ClearedAt, &m.PeerLastReadAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return membership{}, errNotMember
	}
	return m, err
}

// Messages returns up to limit messages newer than after (the caller's
// cleared_at) and strictly older than before, newest first.
func (r *PGRepository) Messages(ctx context.Context, matchID string, after *time.Time, before *time.Time, limit int) ([]Message, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, conversation_id, sender_id, body, created_at
		FROM messages
		WHERE conversation_id = $1
		  AND created_at > COALESCE($2, '-infinity'::timestamptz)
		  AND created_at < COALESCE($3, 'infinity'::timestamptz)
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
	defer func() { _ = tx.Rollback(ctx) }()

	// Lock the match row: a concurrent unmatch/block cannot slip in between
	// the membership check and the insert.
	var active bool
	err = tx.QueryRow(ctx, `
		SELECT TRUE FROM matches m
		JOIN conversation_participants cp ON cp.conversation_id = m.id AND cp.user_id = $2
		WHERE m.id = $1 AND m.ended_at IS NULL
		FOR UPDATE OF m
	`, matchID, senderID).Scan(&active)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, errNotMember
	}
	if err != nil {
		return Message{}, err
	}

	var m Message
	if err := tx.QueryRow(ctx, `
		INSERT INTO messages (conversation_id, sender_id, body) VALUES ($1, $2, $3)
		RETURNING id, conversation_id, sender_id, body, created_at
	`, matchID, senderID, body).Scan(&m.ID, &m.MatchID, &m.SenderID, &m.Body, &m.CreatedAt); err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE conversations SET last_message_at = $2 WHERE id = $1`, matchID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE conversation_participants SET last_read_at = $3 WHERE conversation_id = $1 AND user_id = $2
	`, matchID, senderID, m.CreatedAt); err != nil {
		return Message{}, err
	}
	return m, tx.Commit(ctx)
}

func (r *PGRepository) MarkRead(ctx context.Context, userID, matchID string) (time.Time, error) {
	var readAt time.Time
	err := r.db.QueryRow(ctx, `
		UPDATE conversation_participants cp SET last_read_at = clock_timestamp()
		FROM matches m
		WHERE cp.conversation_id = $2 AND cp.user_id = $1 AND m.id = cp.conversation_id AND m.ended_at IS NULL
		RETURNING cp.last_read_at
	`, userID, matchID).Scan(&readAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, errNotMember
	}
	return readAt, err
}

func (r *PGRepository) Clear(ctx context.Context, userID, matchID string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE conversation_participants cp
		SET cleared_at = clock_timestamp(), last_read_at = clock_timestamp()
		FROM matches m
		WHERE cp.conversation_id = $2 AND cp.user_id = $1 AND m.id = cp.conversation_id AND m.ended_at IS NULL
	`, userID, matchID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errNotMember
	}
	return nil
}

// End terminates an active match (unmatch) and returns the peer id.
func (r *PGRepository) End(ctx context.Context, userID, matchID string) (string, error) {
	var peerID string
	err := r.db.QueryRow(ctx, `
		UPDATE matches SET ended_at = NOW(), ended_by = $1
		WHERE id = $2 AND ended_at IS NULL AND (user_a_id = $1 OR user_b_id = $1)
		RETURNING CASE WHEN user_a_id = $1 THEN user_b_id ELSE user_a_id END
	`, userID, matchID).Scan(&peerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errNotMember
	}
	return peerID, err
}

func (r *PGRepository) FirstName(ctx context.Context, userID string) (string, error) {
	var name string
	err := r.db.QueryRow(ctx, `SELECT first_name FROM profiles WHERE user_id = $1`, userID).Scan(&name)
	return name, err
}
