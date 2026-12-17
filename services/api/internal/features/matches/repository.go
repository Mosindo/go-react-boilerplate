package matches

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRepositoryTargetUnavailable = errors.New("target unavailable")
	ErrRepositoryActorIncomplete   = errors.New("actor profile incomplete")
	ErrRepositoryAlreadySwiped     = errors.New("already swiped")
	ErrRepositoryNotFound          = errors.New("match not found")
)

type Repository interface {
	Swipe(ctx context.Context, actorID, targetID, action string) (SwipeOutcome, error)
	Unmatch(ctx context.Context, userID, matchID string) (RemovedMatch, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// LockPair serialises all matching operations for a pair of users. Without
// it, two simultaneous mutual likes could each miss the other's uncommitted
// row and never produce a match.
func LockPair(ctx context.Context, tx pgx.Tx, a, b string) error {
	low, high := a, b
	if high < low {
		low, high = high, low
	}
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, low+":"+high)
	return err
}

// CreateMatch inserts the match and its conversation inside tx.
func CreateMatch(ctx context.Context, tx pgx.Tx, a, b string) (matchID, conversationID string, err error) {
	err = tx.QueryRow(ctx, `
		INSERT INTO matches (user_low_id, user_high_id)
		VALUES (LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid))
		ON CONFLICT (user_low_id, user_high_id) DO UPDATE SET user_low_id = EXCLUDED.user_low_id
		RETURNING id
	`, a, b).Scan(&matchID)
	if err != nil {
		return "", "", err
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO conversations (match_id) VALUES ($1)
		ON CONFLICT (match_id) DO UPDATE SET match_id = EXCLUDED.match_id
		RETURNING id
	`, matchID).Scan(&conversationID)
	if err != nil {
		return "", "", err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO conversation_participants (conversation_id, user_id)
		VALUES ($1, $2), ($1, $3)
		ON CONFLICT DO NOTHING
	`, conversationID, a, b)
	return matchID, conversationID, err
}

// DeleteMatchBetween removes the match (and, by cascade, the conversation)
// between two users inside tx. It returns ok=false when there was none.
func DeleteMatchBetween(ctx context.Context, tx pgx.Tx, a, b string) (RemovedMatch, bool, error) {
	var removed RemovedMatch
	err := tx.QueryRow(ctx, `
		WITH m AS (
			SELECT id FROM matches
			WHERE user_low_id = LEAST($1::uuid, $2::uuid) AND user_high_id = GREATEST($1::uuid, $2::uuid)
		), c AS (
			SELECT conversations.id FROM conversations JOIN m ON m.id = conversations.match_id
		), d AS (
			DELETE FROM matches WHERE id IN (SELECT id FROM m) RETURNING id
		)
		SELECT d.id::text, COALESCE((SELECT id::text FROM c), '') FROM d
	`, a, b).Scan(&removed.MatchID, &removed.ConversationID)
	if errors.Is(err, pgx.ErrNoRows) {
		return RemovedMatch{}, false, nil
	}
	if err != nil {
		return RemovedMatch{}, false, err
	}
	removed.OtherUserID = b
	return removed, true, nil
}

func (r *PGRepository) Swipe(ctx context.Context, actorID, targetID, action string) (SwipeOutcome, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return SwipeOutcome{}, err
	}
	defer tx.Rollback(ctx)

	if err := LockPair(ctx, tx, actorID, targetID); err != nil {
		return SwipeOutcome{}, err
	}

	var actorReady bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $1 AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
		)
	`, actorID).Scan(&actorReady); err != nil {
		return SwipeOutcome{}, err
	}
	if !actorReady {
		return SwipeOutcome{}, ErrRepositoryActorIncomplete
	}

	var targetAvailable bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $2
			  AND p.discoverable AND NOT p.moderation_hidden
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
			  AND NOT EXISTS (
			    SELECT 1 FROM blocks b
			    WHERE (b.blocker_id = $1 AND b.blocked_id = $2) OR (b.blocker_id = $2 AND b.blocked_id = $1)
			  )
		)
	`, actorID, targetID).Scan(&targetAvailable); err != nil {
		return SwipeOutcome{}, err
	}
	if !targetAvailable {
		return SwipeOutcome{}, ErrRepositoryTargetUnavailable
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO swipes (actor_id, target_id, action) VALUES ($1, $2, $3)
		ON CONFLICT (actor_id, target_id) DO NOTHING
	`, actorID, targetID, action)
	if err != nil {
		return SwipeOutcome{}, err
	}
	if tag.RowsAffected() == 0 {
		return SwipeOutcome{}, ErrRepositoryAlreadySwiped
	}

	outcome := SwipeOutcome{}
	if action == ActionLike {
		var reciprocal bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM swipes WHERE actor_id = $2 AND target_id = $1 AND action = 'like')
		`, actorID, targetID).Scan(&reciprocal); err != nil {
			return SwipeOutcome{}, err
		}
		if reciprocal {
			matchID, conversationID, err := CreateMatch(ctx, tx, actorID, targetID)
			if err != nil {
				return SwipeOutcome{}, err
			}
			outcome = SwipeOutcome{Matched: true, MatchID: matchID, ConversationID: conversationID}
		}
	}
	return outcome, tx.Commit(ctx)
}

// Unmatch deletes the match and turns the caller's like into a pass so the
// two members do not see each other again in discovery.
func (r *PGRepository) Unmatch(ctx context.Context, userID, matchID string) (RemovedMatch, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return RemovedMatch{}, err
	}
	defer tx.Rollback(ctx)

	var otherID string
	err = tx.QueryRow(ctx, `
		SELECT CASE WHEN user_low_id = $2 THEN user_high_id ELSE user_low_id END::text
		FROM matches WHERE id = $1 AND (user_low_id = $2 OR user_high_id = $2)
	`, matchID, userID).Scan(&otherID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return RemovedMatch{}, ErrRepositoryNotFound
		}
		return RemovedMatch{}, err
	}
	if err := LockPair(ctx, tx, userID, otherID); err != nil {
		return RemovedMatch{}, err
	}
	removed, ok, err := DeleteMatchBetween(ctx, tx, userID, otherID)
	if err != nil {
		return RemovedMatch{}, err
	}
	if !ok {
		return RemovedMatch{}, ErrRepositoryNotFound
	}
	if _, err := tx.Exec(ctx, `
		UPDATE swipes SET action = 'pass', updated_at = NOW() WHERE actor_id = $1 AND target_id = $2
	`, userID, otherID); err != nil {
		return RemovedMatch{}, err
	}
	return removed, tx.Commit(ctx)
}
