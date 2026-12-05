package discovery

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Candidates(ctx context.Context, userID string, exclude []string, limit int) ([]candidate, error)
	TouchActivity(ctx context.Context, userID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// candidatesSQL implements the recommendation in two steps:
//
//  1. Hard filters (all mutual): gender preferences, age ranges, distance
//     within both members' max distance, discoverable profile with a photo,
//     not already swiped, no block in either direction, not in the client's
//     current queue.
//  2. Ranking score: reciprocal interest first (people who already liked you
//     lead to matches), then shared interests, recent activity and proximity.
//
// To evolve the algorithm, change the score expression (or replace this
// repository behind the Repository interface): the API contract is unchanged.
const candidatesSQL = `
WITH me AS (
	SELECT p.user_id, p.gender, p.birthdate, p.latitude, p.longitude,
	       pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km
	FROM profiles p
	JOIN preferences pr ON pr.user_id = p.user_id
	WHERE p.user_id = $1
),
pool AS (
	SELECT c.user_id,
	       u.last_active_at,
	       CASE WHEN me.latitude IS NOT NULL AND c.latitude IS NOT NULL
	            THEN haversine_km(me.latitude, me.longitude, c.latitude, c.longitude) END AS distance_km,
	       LEAST(me.max_distance_km, cp.max_distance_km) AS radius_km,
	       EXISTS (
	         SELECT 1 FROM swipes s WHERE s.swiper_id = c.user_id AND s.target_id = me.user_id AND s.action = 'like'
	       ) AS liked_me,
	       (SELECT COUNT(*) FROM user_interests a
	          JOIN user_interests b ON b.interest_id = a.interest_id AND b.user_id = c.user_id
	         WHERE a.user_id = me.user_id) AS shared_interests
	FROM me
	JOIN profiles c ON c.user_id <> me.user_id AND c.is_discoverable
	JOIN preferences cp ON cp.user_id = c.user_id
	JOIN users u ON u.id = c.user_id
	WHERE c.gender = ANY (me.interested_in)
	  AND me.gender = ANY (cp.interested_in)
	  AND c.birthdate >  (CURRENT_DATE - make_interval(years => me.age_max + 1))::DATE
	  AND c.birthdate <= (CURRENT_DATE - make_interval(years => me.age_min))::DATE
	  AND me.birthdate >  (CURRENT_DATE - make_interval(years => cp.age_max + 1))::DATE
	  AND me.birthdate <= (CURRENT_DATE - make_interval(years => cp.age_min))::DATE
	  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
	  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = me.user_id AND s.target_id = c.user_id)
	  AND NOT EXISTS (
	    SELECT 1 FROM blocks b
	    WHERE (b.blocker_id = me.user_id AND b.blocked_id = c.user_id)
	       OR (b.blocker_id = c.user_id AND b.blocked_id = me.user_id)
	  )
	  AND NOT (c.user_id = ANY ($2::UUID[]))
	  AND (
	    me.latitude IS NULL OR c.latitude IS NULL OR (
	      -- cheap bounding box (1° of latitude ~ 111 km) before the exact distance
	      c.latitude BETWEEN me.latitude - LEAST(me.max_distance_km, cp.max_distance_km) / 111.0
	                     AND me.latitude + LEAST(me.max_distance_km, cp.max_distance_km) / 111.0
	      AND haversine_km(me.latitude, me.longitude, c.latitude, c.longitude) <= LEAST(me.max_distance_km, cp.max_distance_km)
	    )
	  )
)
SELECT user_id,
       (CASE WHEN liked_me THEN 3.0 ELSE 0 END)
     + LEAST(shared_interests, 5) * 0.4
     + (CASE WHEN last_active_at > NOW() - INTERVAL '1 day' THEN 1.0
             WHEN last_active_at > NOW() - INTERVAL '7 days' THEN 0.5 ELSE 0 END)
     - COALESCE(distance_km / NULLIF(radius_km, 0), 0.5) AS score
FROM pool
ORDER BY score DESC, user_id
LIMIT $3
`

func (r *PGRepository) Candidates(ctx context.Context, userID string, exclude []string, limit int) ([]candidate, error) {
	if exclude == nil {
		exclude = []string{}
	}
	rows, err := r.db.Query(ctx, candidatesSQL, userID, exclude, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (candidate, error) {
		var c candidate
		err := row.Scan(&c.UserID, &c.Score)
		return c, err
	})
}

// TouchActivity refreshes last_active_at at most every 5 minutes.
func (r *PGRepository) TouchActivity(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET last_active_at = NOW()
		WHERE id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}
