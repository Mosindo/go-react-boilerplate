package discovery

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrRepositoryNotReady = errors.New("viewer profile incomplete")

type Repository interface {
	ViewerReady(ctx context.Context, userID string) (bool, error)
	Touch(ctx context.Context, userID string) error
	Candidates(ctx context.Context, userID string, limit int) ([]Candidate, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) ViewerReady(ctx context.Context, userID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			JOIN preferences pr ON pr.user_id = p.user_id
			WHERE p.user_id = $1 AND p.latitude IS NOT NULL
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
		)
	`, userID).Scan(&ok)
	return ok, err
}

func (r *PGRepository) Touch(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE profiles SET last_active_at = NOW()
		WHERE user_id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}

// Candidates applies every hard filter in SQL:
//   - mutual gender preferences and mutual age ranges,
//   - both members' maximum distance (bounding box first, then haversine),
//   - discoverable, not moderated, at least one photo,
//   - never already swiped by the viewer, never blocked in either direction.
//
// It returns a bounded pool ordered by a cheap prefilter; final ordering is
// delegated to the Ranker.
const candidatesSQL = `
WITH me AS (
  SELECT p.user_id, p.latitude, p.longitude, p.gender, p.birthdate,
         pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km,
         pr.max_distance_km / 111.0 AS dlat,
         pr.max_distance_km / (111.0 * GREATEST(cos(radians(p.latitude)), 0.01)) AS dlng
  FROM profiles p JOIN preferences pr ON pr.user_id = p.user_id
  WHERE p.user_id = $1 AND p.latitude IS NOT NULL
),
pool AS (
  SELECT p.user_id, p.last_active_at, p.created_at, cp.max_distance_km AS their_max,
         me.max_distance_km AS my_max,
         6371 * 2 * asin(sqrt(
           power(sin(radians(p.latitude - me.latitude) / 2), 2) +
           cos(radians(me.latitude)) * cos(radians(p.latitude)) *
           power(sin(radians(p.longitude - me.longitude) / 2), 2))) AS distance_km
  FROM me
  JOIN profiles p ON p.user_id <> me.user_id
  JOIN preferences cp ON cp.user_id = p.user_id
  WHERE p.discoverable AND NOT p.moderation_hidden AND p.latitude IS NOT NULL
    AND p.gender = ANY (me.interested_in)
    AND me.gender = ANY (cp.interested_in)
    AND p.birthdate <= (CURRENT_DATE - make_interval(years => me.age_min))::date
    AND p.birthdate > (CURRENT_DATE - make_interval(years => me.age_max + 1))::date
    AND me.birthdate <= (CURRENT_DATE - make_interval(years => cp.age_min))::date
    AND me.birthdate > (CURRENT_DATE - make_interval(years => cp.age_max + 1))::date
    AND p.latitude BETWEEN me.latitude - me.dlat AND me.latitude + me.dlat
    AND p.longitude BETWEEN me.longitude - me.dlng AND me.longitude + me.dlng
    AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
    AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.actor_id = me.user_id AND s.target_id = p.user_id)
    AND NOT EXISTS (
      SELECT 1 FROM blocks b
      WHERE (b.blocker_id = me.user_id AND b.blocked_id = p.user_id)
         OR (b.blocker_id = p.user_id AND b.blocked_id = me.user_id)
    )
)
SELECT pool.user_id::text, pool.distance_km, pool.my_max, pool.last_active_at, pool.created_at,
       EXISTS (SELECT 1 FROM swipes s WHERE s.actor_id = pool.user_id AND s.target_id = $1 AND s.action = 'like') AS liked_me,
       (SELECT COUNT(*) FROM user_interests a
          JOIN user_interests b ON b.interest_id = a.interest_id AND b.user_id = $1
        WHERE a.user_id = pool.user_id) AS shared
FROM pool
WHERE pool.distance_km <= pool.my_max AND pool.distance_km <= pool.their_max
ORDER BY liked_me DESC, pool.last_active_at DESC, pool.user_id
LIMIT $2
`

func (r *PGRepository) Candidates(ctx context.Context, userID string, limit int) ([]Candidate, error) {
	rows, err := r.db.Query(ctx, candidatesSQL, userID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Candidate, error) {
		var c Candidate
		var maxKm int
		err := row.Scan(&c.UserID, &c.DistanceKm, &maxKm, &c.LastActiveAt, &c.CreatedAt, &c.LikedViewer, &c.SharedInterests)
		c.MaxDistanceKm = float64(maxKm)
		return c, err
	})
}
