package discovery

import (
	"context"
	"errors"
	"math"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoNoProfile = errors.New("viewer has no profile")

type Repository interface {
	GetViewer(ctx context.Context, userID string) (Viewer, error)
	Candidates(ctx context.Context, v Viewer, exclude []string, includeDemo bool, poolSize int) ([]Candidate, error)
	TouchActivity(ctx context.Context, userID string) error
}

type PGRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) *PGRepository {
	return &PGRepository{pool: pool}
}

func (r *PGRepository) GetViewer(ctx context.Context, userID string) (Viewer, error) {
	var v Viewer
	err := r.pool.QueryRow(ctx, `
		SELECT p.user_id, p.gender, p.birthdate, p.latitude, p.longitude,
		       pr.interested_in, pr.min_age, pr.max_age, pr.max_distance_km,
		       (SELECT COUNT(*) FROM photos ph WHERE ph.user_id = p.user_id)
		FROM profiles p
		JOIN preferences pr ON pr.user_id = p.user_id
		WHERE p.user_id = $1
	`, userID).Scan(&v.UserID, &v.Gender, &v.Birthdate, &v.Latitude, &v.Longitude,
		&v.InterestedIn, &v.MinAge, &v.MaxAge, &v.MaxDistanceKm, &v.PhotoCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return Viewer{}, errRepoNoProfile
	}
	return v, err
}

// Candidates returns profiles that satisfy both members' criteria (mutual gender interest,
// mutual age range, each other's max distance), excluding the viewer, already-swiped profiles,
// blocks in either direction, hidden profiles and profiles without photo or location.
// A bounding box on the geo index narrows the scan before the exact distance check.
func (r *PGRepository) Candidates(ctx context.Context, v Viewer, exclude []string, includeDemo bool, poolSize int) ([]Candidate, error) {
	lat, lng := *v.Latitude, *v.Longitude
	latDelta := float64(v.MaxDistanceKm) / 111.0
	lngDelta := float64(v.MaxDistanceKm) / (111.0 * math.Max(math.Cos(lat*math.Pi/180), 0.01))
	if exclude == nil {
		exclude = []string{}
	}

	rows, err := r.pool.Query(ctx, `
		WITH viewer_age AS (
			SELECT date_part('year', age(CURRENT_DATE, $3::date))::int AS years
		)
		SELECT c.user_id, c.dist, c.shared, c.last_active_at, c.created_at, c.bio_len, c.photo_count
		FROM (
			SELECT p.user_id,
			       distance_km($4, $5, p.latitude, p.longitude) AS dist,
			       (SELECT COUNT(*) FROM user_interests a
			          JOIN user_interests b ON b.interest_id = a.interest_id AND b.user_id = $1
			         WHERE a.user_id = p.user_id) AS shared,
			       u.last_active_at,
			       p.created_at,
			       char_length(p.bio) AS bio_len,
			       (SELECT COUNT(*) FROM photos ph WHERE ph.user_id = p.user_id) AS photo_count,
			       pr.max_distance_km AS their_max_distance
			FROM profiles p
			JOIN preferences pr ON pr.user_id = p.user_id
			JOIN users u ON u.id = p.user_id
			CROSS JOIN viewer_age va
			WHERE p.user_id <> $1
			  AND pr.discoverable
			  AND ($11 OR NOT u.is_demo)
			  AND p.latitude BETWEEN $4 - $9 AND $4 + $9
			  AND p.longitude BETWEEN $5 - $10 AND $5 + $10
			  AND p.gender = ANY($6::text[])
			  AND $2 = ANY(pr.interested_in)
			  AND p.birthdate <= (CURRENT_DATE - make_interval(years => $7))::date
			  AND p.birthdate >  (CURRENT_DATE - make_interval(years => $8 + 1))::date
			  AND va.years BETWEEN pr.min_age AND pr.max_age
			  AND NOT (p.user_id = ANY($12::uuid[]))
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
			  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = $1 AND s.target_id = p.user_id)
			  AND NOT EXISTS (
				SELECT 1 FROM blocks b
				WHERE (b.blocker_id = $1 AND b.blocked_id = p.user_id) OR (b.blocker_id = p.user_id AND b.blocked_id = $1)
			  )
		) c
		WHERE c.dist <= $13 AND c.dist <= c.their_max_distance
		ORDER BY c.last_active_at DESC
		LIMIT $14
	`,
		v.UserID, v.Gender, v.Birthdate, lat, lng, v.InterestedIn, v.MinAge, v.MaxAge,
		latDelta, lngDelta, includeDemo, exclude, v.MaxDistanceKm, poolSize,
	)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Candidate, error) {
		var c Candidate
		err := row.Scan(&c.UserID, &c.DistanceKm, &c.SharedInterests, &c.LastActiveAt, &c.ProfileCreated, &c.BioLength, &c.PhotoCount)
		return c, err
	})
}

func (r *PGRepository) TouchActivity(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE users SET last_active_at = NOW()
		WHERE id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}
