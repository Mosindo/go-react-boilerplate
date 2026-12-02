package discovery

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Viewer struct {
	Ready         bool
	MaxDistanceKm int
}

type Repository interface {
	Viewer(ctx context.Context, userID string) (Viewer, error)
	Candidates(ctx context.Context, userID string, includeDemo bool, poolSize int) ([]Candidate, error)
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
		SELECT
			EXISTS (SELECT 1 FROM photos WHERE user_id = $1) AND pr.user_id IS NOT NULL,
			COALESCE(pr.max_distance_km, 0)
		FROM profiles p
		LEFT JOIN preferences pr ON pr.user_id = p.user_id
		WHERE p.user_id = $1
	`, userID).Scan(&v.Ready, &v.MaxDistanceKm)
	if err == pgx.ErrNoRows {
		return Viewer{}, nil
	}
	return v, err
}

// Candidates applies every hard rule in a single query: mutual gender and age preferences,
// distance (when both sides shared a location), visibility, at least one photo, nobody
// already swiped by the viewer and no block in either direction.
func (r *PGRepository) Candidates(ctx context.Context, userID string, includeDemo bool, poolSize int) ([]Candidate, error) {
	rows, err := r.db.Query(ctx, `
		WITH me AS (
			SELECT p.user_id, p.gender, p.lat_approx, p.lng_approx,
			       date_part('year', age(CURRENT_DATE, p.birthdate))::int AS age,
			       pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km
			FROM profiles p JOIN preferences pr ON pr.user_id = p.user_id
			WHERE p.user_id = $1
		),
		eligible AS (
			SELECT c.user_id, u.last_active_at,
			       CASE WHEN me.lat_approx IS NOT NULL AND c.lat_approx IS NOT NULL
			            THEN approx_distance_km(me.lat_approx, me.lng_approx, c.lat_approx, c.lng_approx) END AS distance_km,
			       LEAST(me.max_distance_km, cp.max_distance_km) AS max_km
			FROM me
			JOIN profiles c ON c.user_id <> me.user_id AND c.is_visible
			JOIN preferences cp ON cp.user_id = c.user_id
			JOIN users u ON u.id = c.user_id
			WHERE c.gender = ANY(me.interested_in)
			  AND me.gender = ANY(cp.interested_in)
			  AND c.birthdate <= (CURRENT_DATE - make_interval(years => me.age_min))
			  AND c.birthdate > (CURRENT_DATE - make_interval(years => me.age_max + 1))
			  AND me.age BETWEEN cp.age_min AND cp.age_max
			  AND ($2 OR NOT u.is_demo)
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
			  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.from_user_id = me.user_id AND s.to_user_id = c.user_id)
			  AND NOT EXISTS (
				SELECT 1 FROM blocks b
				WHERE (b.blocker_user_id = me.user_id AND b.blocked_user_id = c.user_id)
				   OR (b.blocker_user_id = c.user_id AND b.blocked_user_id = me.user_id)
			  )
		)
		SELECT e.user_id, e.last_active_at, e.distance_km,
		       (SELECT count(*) FROM user_interests ui
		         JOIN user_interests mine ON mine.interest_id = ui.interest_id AND mine.user_id = $1
		         WHERE ui.user_id = e.user_id)::int,
		       EXISTS (SELECT 1 FROM swipes s WHERE s.from_user_id = e.user_id AND s.to_user_id = $1 AND s.action = 'like')
		FROM eligible e
		WHERE e.distance_km IS NULL OR e.distance_km <= e.max_km
		ORDER BY e.last_active_at DESC, e.user_id
		LIMIT $3
	`, userID, includeDemo, poolSize)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Candidate, error) {
		var c Candidate
		err := row.Scan(&c.UserID, &c.LastActiveAt, &c.DistanceKm, &c.SharedInterests, &c.LikedMe)
		return c, err
	})
}
