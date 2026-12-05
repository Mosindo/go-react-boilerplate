package matching

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errRepoTargetUnavailable = errors.New("target unavailable")
	errRepoAlreadySwiped     = errors.New("already swiped")
	errRepoNotFound          = errors.New("not found")
)

type Repository interface {
	// Swipe records the decision and, for a reciprocal like, creates the match
	// and its conversation atomically. It returns nil when no match was created.
	Swipe(ctx context.Context, swiperID, targetID, action string) (*createdMatch, error)
	// Unmatch dissolves a match the user belongs to and returns the other member.
	Unmatch(ctx context.Context, userID, matchID string) (string, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) Swipe(ctx context.Context, swiperID, targetID, action string) (*createdMatch, error) {
	var created *createdMatch
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		// Serialise decisions on the same pair: two simultaneous likes must
		// produce exactly one match.
		if _, err := tx.Exec(ctx, `
			SELECT pg_advisory_xact_lock(hashtextextended('pair:' || LEAST($1::TEXT, $2::TEXT) || ':' || GREATEST($1::TEXT, $2::TEXT), 0))
		`, swiperID, targetID); err != nil {
			return err
		}

		var available bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM profiles p
				WHERE p.user_id = $2 AND p.is_discoverable
				  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
				  AND NOT EXISTS (
					SELECT 1 FROM blocks b
					WHERE (b.blocker_id = $1 AND b.blocked_id = $2) OR (b.blocker_id = $2 AND b.blocked_id = $1)
				  )
			)
		`, swiperID, targetID).Scan(&available); err != nil {
			return err
		}
		if !available {
			return errRepoTargetUnavailable
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, $3)
		`, swiperID, targetID, action); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return errRepoAlreadySwiped
			}
			return err
		}
		if action != ActionLike {
			return nil
		}

		var reciprocal bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_id = $2 AND target_id = $1 AND action = 'like')
		`, swiperID, targetID).Scan(&reciprocal); err != nil {
			return err
		}
		if !reciprocal {
			return nil
		}

		var m createdMatch
		err := tx.QueryRow(ctx, `
			INSERT INTO matches (user_low_id, user_high_id)
			VALUES (LEAST($1::UUID, $2::UUID), GREATEST($1::UUID, $2::UUID))
			ON CONFLICT (user_low_id, user_high_id) DO NOTHING
			RETURNING id
		`, swiperID, targetID).Scan(&m.MatchID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // already matched: nothing new to announce
		}
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO conversations (match_id) VALUES ($1) RETURNING id
		`, m.MatchID).Scan(&m.ConversationID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO conversation_participants (conversation_id, user_id) VALUES ($1, $2), ($1, $3)
		`, m.ConversationID, swiperID, targetID); err != nil {
			return err
		}
		created = &m
		return nil
	})
	return created, err
}

func (r *PGRepository) Unmatch(ctx context.Context, userID, matchID string) (string, error) {
	var otherID string
	err := r.db.QueryRow(ctx, `
		DELETE FROM matches
		WHERE id = $1 AND (user_low_id = $2 OR user_high_id = $2)
		RETURNING CASE WHEN user_low_id = $2 THEN user_high_id ELSE user_low_id END
	`, matchID, userID).Scan(&otherID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errRepoNotFound
	}
	return otherID, err
}
