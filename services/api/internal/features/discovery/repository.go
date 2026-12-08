package discovery

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errRepoAlreadySwiped = errors.New("already swiped")
	errRepoNotSwipeable  = errors.New("target not swipeable")
)

type Repository interface {
	Candidates(ctx context.Context, viewerID string, limit int) ([]string, error)
	RecordSwipe(ctx context.Context, swiperID, targetID, action string) (swipeResult, error)
	ResetPasses(ctx context.Context, userID string) (int, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) Candidates(ctx context.Context, viewerID string, limit int) ([]string, error) {
	rows, err := r.db.Query(ctx, candidatesSQL, rankingArgs(viewerID, limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]string, 0, limit)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// RecordSwipe stores a like/pass and creates the match when the like is mutual.
//
// Integrity guarantees:
//   - one decision per (swiper, target): primary key, no repeated likes;
//   - one match per pair: ordered pair + unique constraint;
//   - no lost match when both users like each other at the same instant: a
//     transaction-scoped advisory lock on the pair serializes the two swipes.
func (r *PGRepository) RecordSwipe(ctx context.Context, swiperID, targetID, action string) (swipeResult, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return swipeResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtextextended(LEAST($1::text, $2::text) || ':' || GREATEST($1::text, $2::text), 0))
	`, swiperID, targetID); err != nil {
		return swipeResult{}, err
	}

	var swipeable bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $2 AND p.is_visible AND p.first_name <> ''
			  AND p.birthdate IS NOT NULL AND p.gender IS NOT NULL
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
		) AND NOT EXISTS (
			SELECT 1 FROM blocks b
			WHERE (b.blocker_id = $1 AND b.blocked_id = $2) OR (b.blocker_id = $2 AND b.blocked_id = $1)
		)
	`, swiperID, targetID).Scan(&swipeable); err != nil {
		return swipeResult{}, err
	}
	if !swipeable {
		return swipeResult{}, errRepoNotSwipeable
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, $3)
		ON CONFLICT (swiper_id, target_id) DO NOTHING
	`, swiperID, targetID, action)
	if err != nil {
		return swipeResult{}, err
	}
	if tag.RowsAffected() == 0 {
		return swipeResult{}, errRepoAlreadySwiped
	}

	result := swipeResult{}
	if action == ActionLike {
		var mutual bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_id = $2 AND target_id = $1 AND action = 'like')
		`, swiperID, targetID).Scan(&mutual); err != nil {
			return swipeResult{}, err
		}
		if mutual {
			err := tx.QueryRow(ctx, `
				INSERT INTO matches (user_low_id, user_high_id)
				VALUES (LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid))
				ON CONFLICT (user_low_id, user_high_id) DO NOTHING
				RETURNING id, created_at
			`, swiperID, targetID).Scan(&result.MatchID, &result.CreatedAt)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return swipeResult{}, err
			}
			if result.MatchID != "" {
				if _, err := tx.Exec(ctx, `
					INSERT INTO match_members (match_id, user_id) VALUES ($1, $2), ($1, $3)
				`, result.MatchID, swiperID, targetID); err != nil {
					return swipeResult{}, err
				}
				result.Matched = true
			}
		}
	}

	return result, tx.Commit(ctx)
}

// ResetPasses lets passed profiles appear again (likes are kept).
func (r *PGRepository) ResetPasses(ctx context.Context, userID string) (int, error) {
	tag, err := r.db.Exec(ctx, `DELETE FROM swipes WHERE swiper_id = $1 AND action = 'pass'`, userID)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}
