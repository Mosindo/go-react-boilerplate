package discovery

import (
	"context"
	"errors"

	"example.com/api/internal/features/profiles"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrProfileIncomplete = errors.New("complete your profile (with at least one photo) to discover people")

// reportHideThreshold hides a profile from discovery once this many distinct
// people have open reports against it, pending moderation.
const reportHideThreshold = 3

// Recommender selects and ranks candidate profiles. The SQL implementation is
// the default; a smarter ranking (collaborative filtering, embeddings...) can
// be plugged in behind the same interface later.
type Recommender interface {
	Candidates(ctx context.Context, userID string, limit int) ([]profiles.CardRow, error)
}

type Repository interface {
	Recommender
	ProfileComplete(ctx context.Context, userID string) (bool, error)
	TouchActivity(ctx context.Context, userID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) ProfileComplete(ctx context.Context, userID string) (bool, error) {
	var complete bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM profiles WHERE user_id = $1)
		   AND EXISTS (SELECT 1 FROM photos WHERE user_id = $1)
	`, userID).Scan(&complete)
	return complete, err
}

func (r *PGRepository) TouchActivity(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE profiles SET last_active_at = NOW()
		WHERE user_id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}

// Candidates applies every hard rule server-side:
//   - mutual gender preferences and mutual age ranges,
//   - distance within both people's maximum distance (when both are located),
//   - never yourself, never already-swiped profiles, never blocked (either way),
//   - only discoverable profiles with at least one photo,
//   - profiles with too many open reports are held back.
//
// Ranking favours people who already liked you, shared interests, recent
// activity and proximity.
func (r *PGRepository) Candidates(ctx context.Context, userID string, limit int) ([]profiles.CardRow, error) {
	rows, err := r.db.Query(ctx, `
		WITH me AS (
			SELECT user_id, gender, birthdate, interested_in, age_min, age_max, max_distance_km, latitude, longitude
			FROM profiles WHERE user_id = $1
		),
		my_interests AS (
			SELECT interest_id FROM user_interests WHERE user_id = $1
		),
		candidates AS (
			SELECT c.*,
			       `+profiles.DistanceSQL("me", "c")+` AS distance_km
			FROM me
			JOIN profiles c ON c.user_id <> me.user_id
			WHERE c.discoverable
			  AND c.gender = ANY (me.interested_in)
			  AND me.gender = ANY (c.interested_in)
			  AND c.birthdate <= (CURRENT_DATE - make_interval(years => me.age_min))
			  AND c.birthdate >  (CURRENT_DATE - make_interval(years => me.age_max + 1))
			  AND me.birthdate <= (CURRENT_DATE - make_interval(years => c.age_min))
			  AND me.birthdate >  (CURRENT_DATE - make_interval(years => c.age_max + 1))
			  AND (
			    me.latitude IS NULL OR c.latitude IS NULL
			    OR c.latitude BETWEEN me.latitude - LEAST(me.max_distance_km, c.max_distance_km) / 111.0
			                      AND me.latitude + LEAST(me.max_distance_km, c.max_distance_km) / 111.0
			  )
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
			  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = me.user_id AND s.target_id = c.user_id)
			  AND NOT `+profiles.BlockedEitherWaySQL("me.user_id", "c.user_id")+`
			  AND (
			    SELECT COUNT(DISTINCT rp.reporter_id) FROM reports rp
			    WHERE rp.reported_id = c.user_id AND rp.status = 'open'
			  ) < $3
		)
		SELECT c.user_id, c.first_name, c.birthdate, c.gender, c.bio, c.occupation, c.relationship_goal, c.city,
		       c.distance_km, c.show_distance
		FROM candidates c, me
		WHERE c.distance_km IS NULL OR c.distance_km <= LEAST(me.max_distance_km, c.max_distance_km)
		ORDER BY (
		    CASE WHEN EXISTS (
		      SELECT 1 FROM swipes s WHERE s.swiper_id = c.user_id AND s.target_id = me.user_id AND s.direction = 'like'
		    ) THEN 3 ELSE 0 END
		  + LEAST(3, (SELECT COUNT(*) FROM user_interests ui
		              WHERE ui.user_id = c.user_id AND ui.interest_id IN (SELECT interest_id FROM my_interests))) * 0.5
		  + CASE WHEN c.last_active_at > NOW() - INTERVAL '3 days' THEN 1
		         WHEN c.last_active_at > NOW() - INTERVAL '14 days' THEN 0.5 ELSE 0 END
		  - COALESCE(c.distance_km / GREATEST(me.max_distance_km, 1), 1) * 1.5
		) DESC, c.last_active_at DESC, c.user_id
		LIMIT $2
	`, userID, limit, reportHideThreshold)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (profiles.CardRow, error) {
		var c profiles.CardRow
		err := row.Scan(&c.UserID, &c.FirstName, &c.Birthdate, &c.Gender, &c.Bio, &c.Occupation,
			&c.RelationshipGoal, &c.City, &c.DistanceKm, &c.ShowDistance)
		return c, err
	})
}
