package matching

import (
	"context"
	"errors"

	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errRepoAlreadySwiped = errors.New("already swiped")
	errRepoTargetGone    = errors.New("target not available")
	errRepoNotReady      = errors.New("swiper profile incomplete")
	errRepoNotFound      = errors.New("not found")
)

type Repository interface {
	Swipe(ctx context.Context, fromUserID, toUserID, action string) (*storedMatch, error)
	ReceivedLikes(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) ([]storedLike, error)
	EndMatch(ctx context.Context, userID, matchID string) (endedMatch, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// Swipe records a like/pass and, when a like is reciprocal, creates the match, its
// conversation and both notifications in the same transaction.
//
// Concurrency: an advisory lock on the (ordered) pair (shared with blocks and unmatches) serializes two members liking each
// other at the same instant, so the reciprocal like is always seen by exactly one of the
// two transactions and the pair can never end up liked-both-ways without a match.
func (r *PGRepository) Swipe(ctx context.Context, fromUserID, toUserID, action string) (*storedMatch, error) {
	var result *storedMatch
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := LockPair(ctx, tx, fromUserID, toUserID); err != nil {
			return err
		}

		var ready bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM profiles WHERE user_id = $1)
			   AND EXISTS (SELECT 1 FROM preferences WHERE user_id = $1)
			   AND EXISTS (SELECT 1 FROM photos WHERE user_id = $1)
		`, fromUserID).Scan(&ready); err != nil {
			return err
		}
		if !ready {
			return errRepoNotReady
		}

		var available bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM profiles p
				JOIN preferences tp ON tp.user_id = p.user_id
				JOIN profiles me ON me.user_id = $1
				WHERE p.user_id = $2 AND p.is_visible
				  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
				  -- The target's own preferences must accept the swiper (same rule as discovery),
				  -- so a like sent by id cannot bypass them.
				  AND me.gender = ANY(tp.interested_in)
				  AND date_part('year', age(CURRENT_DATE, me.birthdate))::int BETWEEN tp.age_min AND tp.age_max
				  AND NOT EXISTS (
					SELECT 1 FROM blocks b
					WHERE (b.blocker_user_id = $1 AND b.blocked_user_id = $2)
					   OR (b.blocker_user_id = $2 AND b.blocked_user_id = $1)
				  )
			)
		`, fromUserID, toUserID).Scan(&available); err != nil {
			return err
		}
		if !available {
			return errRepoTargetGone
		}

		tag, err := tx.Exec(ctx, `
			INSERT INTO swipes (from_user_id, to_user_id, action) VALUES ($1, $2, $3)
			ON CONFLICT (from_user_id, to_user_id) DO NOTHING
		`, fromUserID, toUserID, action)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errRepoAlreadySwiped
		}
		if action != ActionLike {
			return nil
		}

		var reciprocal bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM swipes WHERE from_user_id = $2 AND to_user_id = $1 AND action = 'like')
		`, fromUserID, toUserID).Scan(&reciprocal); err != nil {
			return err
		}
		if !reciprocal {
			return nil
		}

		m := &storedMatch{NotificationIDs: map[string]string{}}
		err = tx.QueryRow(ctx, `
			INSERT INTO matches (user_a_id, user_b_id)
			VALUES (LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid))
			ON CONFLICT (user_a_id, user_b_id) DO NOTHING
			RETURNING id, created_at
		`, fromUserID, toUserID).Scan(&m.MatchID, &m.CreatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // pair already matched once (e.g. ended): never recreate silently
		}
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO conversations (match_id) VALUES ($1) RETURNING id`, m.MatchID).Scan(&m.ConversationID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO conversation_participants (conversation_id, user_id) VALUES ($1, $2), ($1, $3)
		`, m.ConversationID, fromUserID, toUserID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			INSERT INTO notifications (user_id, type, title, body, data)
			SELECT n.user_id, 'match', 'Nouveau match !',
			       'Vous et ' || peer.first_name || ' vous plaisez mutuellement. Lancez la conversation !',
			       jsonb_build_object('matchId', $3::text, 'conversationId', $4::text, 'userId', peer.user_id::text)
			FROM (VALUES ($1::uuid, $2::uuid), ($2::uuid, $1::uuid)) AS n(user_id, peer_id)
			JOIN profiles peer ON peer.user_id = n.peer_id
			RETURNING user_id, id
		`, fromUserID, toUserID, m.MatchID, m.ConversationID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var uid, nid string
			if err := rows.Scan(&uid, &nid); err != nil {
				return err
			}
			m.NotificationIDs[uid] = nid
		}
		if err := rows.Err(); err != nil {
			return err
		}
		result = m
		return nil
	})
	return result, err
}

// ReceivedLikes lists members who liked userID and are still waiting for an answer.
func (r *PGRepository) ReceivedLikes(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) ([]storedLike, error) {
	args := []any{userID, limit}
	cursorClause := ""
	if cursor != nil {
		cursorClause = `AND (s.created_at, s.from_user_id) < ($3, $4::uuid)`
		args = append(args, cursor.At, cursor.ID)
	}
	rows, err := r.db.Query(ctx, `
		SELECT s.from_user_id, s.created_at
		FROM swipes s
		JOIN profiles p ON p.user_id = s.from_user_id AND p.is_visible
		WHERE s.to_user_id = $1 AND s.action = 'like'
		  AND NOT EXISTS (SELECT 1 FROM swipes mine WHERE mine.from_user_id = $1 AND mine.to_user_id = s.from_user_id)
		  AND NOT EXISTS (
			SELECT 1 FROM blocks b
			WHERE (b.blocker_user_id = $1 AND b.blocked_user_id = s.from_user_id)
			   OR (b.blocker_user_id = s.from_user_id AND b.blocked_user_id = $1)
		  )
		  `+cursorClause+`
		ORDER BY s.created_at DESC, s.from_user_id DESC
		LIMIT $2
	`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (storedLike, error) {
		var l storedLike
		err := row.Scan(&l.UserID, &l.LikedAt)
		return l, err
	})
}

func (r *PGRepository) EndMatch(ctx context.Context, userID, matchID string) (endedMatch, error) {
	var e endedMatch
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			SELECT CASE WHEN user_a_id = $2 THEN user_b_id ELSE user_a_id END
			FROM matches WHERE id = $1 AND ($2 = user_a_id OR $2 = user_b_id)
		`, matchID, userID).Scan(&e.PeerUserID)
		if errors.Is(err, pgx.ErrNoRows) {
			return errRepoNotFound
		}
		if err != nil {
			return err
		}
		if err := LockPair(ctx, tx, userID, e.PeerUserID); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `
			UPDATE matches m SET ended_at = NOW(), ended_by_user_id = $2
			FROM conversations c
			WHERE m.id = $1 AND c.match_id = m.id AND m.ended_at IS NULL
			RETURNING m.id, c.id
		`, matchID, userID).Scan(&e.MatchID, &e.ConversationID)
		if errors.Is(err, pgx.ErrNoRows) {
			return errRepoNotFound
		}
		if err != nil {
			return err
		}
		return DeleteMatchNotifications(ctx, tx, e.MatchID)
	})
	return e, err
}

// LockPair serializes every write that concerns the same two members (swipe, match,
// unmatch, block) for the duration of the transaction.
func LockPair(ctx context.Context, tx pgx.Tx, a, b string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(LEAST($1::text, $2::text) || ':' || GREATEST($1::text, $2::text), 0))`, a, b)
	return err
}

// DeleteMatchNotifications removes "new match" notifications once a match is over, so
// they no longer show the other member's name.
func DeleteMatchNotifications(ctx context.Context, tx pgx.Tx, matchID string) error {
	_, err := tx.Exec(ctx, `DELETE FROM notifications WHERE type = 'match' AND data->>'matchId' = $1`, matchID)
	return err
}
