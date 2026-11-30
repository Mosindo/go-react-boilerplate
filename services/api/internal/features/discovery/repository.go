package discovery

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/features/profiles"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoNoProfile = errors.New("viewer has no profile")

// Viewer is the context of the member browsing profiles.
type Viewer struct {
	UserID        string
	Gender        string
	Birthdate     time.Time
	InterestedIn  []string
	AgeMin        int
	AgeMax        int
	MaxDistanceKm int
	HasLocation   bool
	HasPhoto      bool
}

type SwipeOutcome struct {
	NewLike  bool
	MatchID  string
	NewMatch bool
}

type likeRow struct {
	UserID  string
	LikedAt time.Time
}

type Repository interface {
	Viewer(ctx context.Context, userID string) (Viewer, error)
	Candidates(ctx context.Context, v Viewer, oldest, youngest time.Time, age, pool int, showDemo bool) ([]Candidate, error)
	CanLike(ctx context.Context, v Viewer, targetID string, oldest, youngest time.Time, age int, showDemo bool) (bool, error)
	Swipe(ctx context.Context, swiperID, targetID, action string) (SwipeOutcome, error)
	LikesReceived(ctx context.Context, userID string, limit, offset int, showDemo bool) ([]likeRow, error)
	ResetPasses(ctx context.Context, userID string) (int64, error)
	TouchActivity(ctx context.Context, userID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) Viewer(ctx context.Context, userID string) (Viewer, error) {
	var v Viewer
	err := r.db.QueryRow(ctx, `
		SELECT p.user_id, p.gender, p.birthdate, pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km,
		       p.latitude IS NOT NULL,
		       EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
		FROM profiles p
		JOIN preferences pr ON pr.user_id = p.user_id
		WHERE p.user_id = $1
	`, userID).Scan(&v.UserID, &v.Gender, &v.Birthdate, &v.InterestedIn, &v.AgeMin, &v.AgeMax, &v.MaxDistanceKm, &v.HasLocation, &v.HasPhoto)
	if errors.Is(err, pgx.ErrNoRows) {
		return Viewer{}, errRepoNoProfile
	}
	return v, err
}

// compatibilitySQL holds the mutual-compatibility rules shared by the feed
// and like validation. Parameters:
//
//	$1 viewer id, $2 oldest birthdate, $3 youngest birthdate,
//	$4 viewer age, $5 show demo profiles.
//
// Aliases: me (viewer profile), mp (viewer preferences), c (candidate
// profile), cp (candidate preferences), u (candidate user), d.km (distance).
const compatibilitySQL = `
	c.user_id <> me.user_id
	AND c.discoverable
	AND c.gender = ANY(mp.interested_in)
	AND me.gender = ANY(cp.interested_in)
	AND c.birthdate BETWEEN $2 AND $3
	AND $4 BETWEEN cp.age_min AND cp.age_max
	AND (NOT u.is_demo OR $5)
	AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
	AND NOT EXISTS (
		SELECT 1 FROM blocks bl
		WHERE (bl.blocker_id = me.user_id AND bl.blocked_id = c.user_id)
		   OR (bl.blocker_id = c.user_id AND bl.blocked_id = me.user_id)
	)`

var fromSQL = `
	FROM profiles me
	JOIN preferences mp ON mp.user_id = me.user_id
	JOIN profiles c ON TRUE
	JOIN preferences cp ON cp.user_id = c.user_id
	JOIN users u ON u.id = c.user_id
	CROSS JOIN LATERAL (
		SELECT CASE WHEN me.latitude IS NOT NULL AND c.latitude IS NOT NULL
		            THEN ` + profiles.DistanceSQL("me.latitude", "me.longitude", "c.latitude", "c.longitude") + `
		       END AS km
	) d`

func (r *PGRepository) Candidates(ctx context.Context, v Viewer, oldest, youngest time.Time, age, pool int, showDemo bool) ([]Candidate, error) {
	rows, err := r.db.Query(ctx, `
		SELECT c.user_id, u.last_active_at, u.created_at,
		       EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = c.user_id AND s.target_id = me.user_id AND s.action = 'like'),
		       (SELECT COUNT(*) FROM user_interests a
		          JOIN user_interests b ON b.interest_id = a.interest_id AND b.user_id = me.user_id
		         WHERE a.user_id = c.user_id),
		       d.km
		`+fromSQL+`
		WHERE me.user_id = $1
		  AND `+compatibilitySQL+`
		  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = me.user_id AND s.target_id = c.user_id)
		  AND (
		    me.latitude IS NULL OR c.latitude IS NULL OR (
		      c.latitude BETWEEN me.latitude - LEAST(mp.max_distance_km, cp.max_distance_km) / 111.0
		                     AND me.latitude + LEAST(mp.max_distance_km, cp.max_distance_km) / 111.0
		      AND d.km <= LEAST(mp.max_distance_km, cp.max_distance_km)
		    )
		  )
		ORDER BY u.last_active_at DESC
		LIMIT $6
	`, v.UserID, oldest, youngest, age, showDemo, pool)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Candidate, 0, pool)
	for rows.Next() {
		var c Candidate
		if err := rows.Scan(&c.UserID, &c.LastActiveAt, &c.CreatedAt, &c.LikedViewer, &c.SharedInterests, &c.DistanceKm); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CanLike validates a like server side: the target must be compatible with
// the viewer (distance excepted, members move), or must have liked the
// viewer first (likes received screen). Blocks always win.
func (r *PGRepository) CanLike(ctx context.Context, v Viewer, targetID string, oldest, youngest time.Time, age int, showDemo bool) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT
		  EXISTS (
		    SELECT 1 `+fromSQL+`
		    WHERE me.user_id = $1 AND c.user_id = $6 AND `+compatibilitySQL+`
		  )
		  OR (
		    EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = $6 AND s.target_id = $1 AND s.action = 'like')
		    AND EXISTS (SELECT 1 FROM profiles p WHERE p.user_id = $6)
		    AND NOT EXISTS (
		      SELECT 1 FROM blocks bl
		      WHERE (bl.blocker_id = $1 AND bl.blocked_id = $6) OR (bl.blocker_id = $6 AND bl.blocked_id = $1)
		    )
		  )
	`, v.UserID, oldest, youngest, age, showDemo, targetID).Scan(&ok)
	return ok, err
}

// Swipe records a like or pass and creates the match when the like is
// reciprocal. A transaction-scoped advisory lock on the unordered pair makes
// two simultaneous likes produce exactly one match.
func (r *PGRepository) Swipe(ctx context.Context, swiperID, targetID, action string) (SwipeOutcome, error) {
	var out SwipeOutcome
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	a, b := swiperID, targetID
	if b < a {
		a, b = b, a
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 42))`, a+":"+b); err != nil {
		return out, err
	}

	var existing string
	err = tx.QueryRow(ctx, `SELECT action FROM swipes WHERE swiper_id = $1 AND target_id = $2`, swiperID, targetID).Scan(&existing)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}

	switch {
	case existing == "":
		if _, err := tx.Exec(ctx, `INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, $3)`, swiperID, targetID, action); err != nil {
			return out, err
		}
		out.NewLike = action == ActionLike
	case existing == ActionPass && action == ActionLike:
		if _, err := tx.Exec(ctx, `UPDATE swipes SET action = 'like', updated_at = NOW() WHERE swiper_id = $1 AND target_id = $2`, swiperID, targetID); err != nil {
			return out, err
		}
		out.NewLike = true
	default:
		// Repeated like/pass, or a pass after a like: idempotent no-op.
	}

	if existing == ActionLike || out.NewLike {
		var reciprocal bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_id = $1 AND target_id = $2 AND action = 'like')
		`, targetID, swiperID).Scan(&reciprocal); err != nil {
			return out, err
		}
		if reciprocal {
			err := tx.QueryRow(ctx, `
				INSERT INTO matches (user_a_id, user_b_id) VALUES ($1, $2)
				ON CONFLICT (user_a_id, user_b_id) DO NOTHING
				RETURNING id
			`, a, b).Scan(&out.MatchID)
			switch {
			case err == nil:
				out.NewMatch = true
				if _, err := tx.Exec(ctx, `
					INSERT INTO match_members (match_id, user_id) VALUES ($1, $2), ($1, $3)
				`, out.MatchID, a, b); err != nil {
					return out, err
				}
			case errors.Is(err, pgx.ErrNoRows):
				if err := tx.QueryRow(ctx, `SELECT id FROM matches WHERE user_a_id = $1 AND user_b_id = $2`, a, b).Scan(&out.MatchID); err != nil && !errors.Is(err, pgx.ErrNoRows) {
					return out, err
				}
			default:
				return out, err
			}
		}
	}

	return out, tx.Commit(ctx)
}

func (r *PGRepository) LikesReceived(ctx context.Context, userID string, limit, offset int, showDemo bool) ([]likeRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.swiper_id, s.updated_at
		FROM swipes s
		JOIN users u ON u.id = s.swiper_id
		WHERE s.target_id = $1 AND s.action = 'like'
		  AND (NOT u.is_demo OR $4)
		  AND EXISTS (SELECT 1 FROM profiles p WHERE p.user_id = s.swiper_id)
		  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = s.swiper_id)
		  AND NOT EXISTS (SELECT 1 FROM swipes mine WHERE mine.swiper_id = $1 AND mine.target_id = s.swiper_id)
		  AND NOT EXISTS (
		    SELECT 1 FROM blocks bl
		    WHERE (bl.blocker_id = $1 AND bl.blocked_id = s.swiper_id) OR (bl.blocker_id = s.swiper_id AND bl.blocked_id = $1)
		  )
		ORDER BY s.updated_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset, showDemo)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (likeRow, error) {
		var l likeRow
		err := row.Scan(&l.UserID, &l.LikedAt)
		return l, err
	})
}

func (r *PGRepository) ResetPasses(ctx context.Context, userID string) (int64, error) {
	tag, err := r.db.Exec(ctx, `DELETE FROM swipes WHERE swiper_id = $1 AND action = 'pass'`, userID)
	return tag.RowsAffected(), err
}

func (r *PGRepository) TouchActivity(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET last_active_at = NOW()
		WHERE id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}
