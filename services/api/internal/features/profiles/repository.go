package profiles

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/platform/geo"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	ListInterests(ctx context.Context) ([]Interest, error)
	CountInterests(ctx context.Context, ids []int) (int, error)
	GetOwnProfile(ctx context.Context, userID string) (*OwnProfile, error)
	GetPreferences(ctx context.Context, userID string) (Preferences, error)
	UpsertProfile(ctx context.Context, userID string, input ProfileInput) error
	UpsertPreferences(ctx context.Context, userID string, prefs Preferences) error
	UpdateLocation(ctx context.Context, userID string, lat, lon float64, city string) error
	UpdatePrivacy(ctx context.Context, userID string, discoverable, showDistance bool) error
	CanView(ctx context.Context, viewerID, targetID string) (bool, error)
	LoadCards(ctx context.Context, viewerID string, userIDs []string) ([]PublicProfile, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

// DistanceSQL computes the haversine distance (km) between profile aliases
// "v" (viewer) and "p" (target). Shared with discovery.
const DistanceSQL = `(2 * 6371 * asin(least(1, sqrt(
	power(sin(radians(p.latitude - v.latitude) / 2), 2) +
	cos(radians(v.latitude)) * cos(radians(p.latitude)) * power(sin(radians(p.longitude - v.longitude) / 2), 2)
))))`

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.dbPool.Query(ctx, `SELECT id, slug, label FROM interests ORDER BY label`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Interest, error) {
		var i Interest
		err := row.Scan(&i.ID, &i.Slug, &i.Label)
		return i, err
	})
}

func (r *PGRepository) CountInterests(ctx context.Context, ids []int) (int, error) {
	var count int
	err := r.dbPool.QueryRow(ctx, `SELECT COUNT(*) FROM interests WHERE id = ANY($1)`, ids).Scan(&count)
	return count, err
}

func (r *PGRepository) GetOwnProfile(ctx context.Context, userID string) (*OwnProfile, error) {
	var p OwnProfile
	var birthdate time.Time
	err := r.dbPool.QueryRow(ctx, `
		SELECT first_name, birthdate, gender, bio, job_title, city, latitude IS NOT NULL,
		       discoverable, show_distance, updated_at
		FROM profiles WHERE user_id = $1
	`, userID).Scan(&p.FirstName, &birthdate, &p.Gender, &p.Bio, &p.JobTitle, &p.City, &p.HasLocation,
		&p.Discoverable, &p.ShowDistance, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	p.Birthdate = birthdate.Format("2006-01-02")

	photos, err := r.photosByUser(ctx, []string{userID})
	if err != nil {
		return nil, err
	}
	interests, err := r.interestsByUser(ctx, []string{userID})
	if err != nil {
		return nil, err
	}
	p.Photos = nonNil(photos[userID])
	p.Interests = nonNil(interests[userID])
	return &p, nil
}

func (r *PGRepository) GetPreferences(ctx context.Context, userID string) (Preferences, error) {
	var p Preferences
	err := r.dbPool.QueryRow(ctx, `
		SELECT interested_in, age_min, age_max, max_distance_km FROM preferences WHERE user_id = $1
	`, userID).Scan(&p.InterestedIn, &p.AgeMin, &p.AgeMax, &p.MaxDistanceKm)
	if errors.Is(err, pgx.ErrNoRows) {
		return Preferences{}, ErrNotFound
	}
	return p, err
}

func (r *PGRepository) UpsertProfile(ctx context.Context, userID string, in ProfileInput) error {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, city)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id) DO UPDATE SET
			first_name = EXCLUDED.first_name,
			birthdate = EXCLUDED.birthdate,
			gender = EXCLUDED.gender,
			bio = EXCLUDED.bio,
			job_title = EXCLUDED.job_title,
			city = CASE WHEN EXCLUDED.city = '' THEN profiles.city ELSE EXCLUDED.city END,
			updated_at = NOW()
	`, userID, in.FirstName, in.Birthdate, in.Gender, in.Bio, in.JobTitle, in.City); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO preferences (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if len(in.InterestIDs) > 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id) SELECT $1, unnest($2::smallint[])
		`, userID, in.InterestIDs); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) UpsertPreferences(ctx context.Context, userID string, p Preferences) error {
	_, err := r.dbPool.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, age_min, age_max, max_distance_km)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE SET
			interested_in = EXCLUDED.interested_in,
			age_min = EXCLUDED.age_min,
			age_max = EXCLUDED.age_max,
			max_distance_km = EXCLUDED.max_distance_km,
			updated_at = NOW()
	`, userID, p.InterestedIn, p.AgeMin, p.AgeMax, p.MaxDistanceKm)
	return err
}

func (r *PGRepository) UpdateLocation(ctx context.Context, userID string, lat, lon float64, city string) error {
	tag, err := r.dbPool.Exec(ctx, `
		UPDATE profiles
		SET latitude = $2, longitude = $3, location_updated_at = NOW(),
		    city = CASE WHEN $4 = '' THEN city ELSE $4 END,
		    updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lon, city)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PGRepository) UpdatePrivacy(ctx context.Context, userID string, discoverable, showDistance bool) error {
	tag, err := r.dbPool.Exec(ctx, `
		UPDATE profiles SET discoverable = $2, show_distance = $3, updated_at = NOW() WHERE user_id = $1
	`, userID, discoverable, showDistance)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PGRepository) CanView(ctx context.Context, viewerID, targetID string) (bool, error) {
	var allowed bool
	err := r.dbPool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM profiles p
			JOIN users u ON u.id = p.user_id AND u.status = 'active'
			WHERE p.user_id = $2
			  AND NOT EXISTS (
			    SELECT 1 FROM blocks b
			    WHERE (b.blocker_id = $1 AND b.blocked_id = $2) OR (b.blocker_id = $2 AND b.blocked_id = $1)
			  )
			  AND (
			    p.discoverable
			    OR EXISTS (
			      SELECT 1 FROM matches m
			      WHERE m.user_low_id = least($1::uuid, $2::uuid)
			        AND m.user_high_id = greatest($1::uuid, $2::uuid)
			        AND m.unmatched_at IS NULL
			    )
			  )
		)
	`, viewerID, targetID).Scan(&allowed)
	return allowed, err
}

func (r *PGRepository) LoadCards(ctx context.Context, viewerID string, userIDs []string) ([]PublicProfile, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city, u.is_demo,
		       CASE WHEN p.show_distance AND v.latitude IS NOT NULL AND p.latitude IS NOT NULL
		             AND `+DistanceSQL+` <= COALESCE(vp.max_distance_km, 50)
		            THEN `+DistanceSQL+` END AS distance_km
		FROM profiles p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN profiles v ON v.user_id = $1
		LEFT JOIN preferences vp ON vp.user_id = $1
		WHERE p.user_id = ANY($2::uuid[])
	`, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	cards, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (PublicProfile, error) {
		var c PublicProfile
		var birthdate time.Time
		var distance *float64
		if err := row.Scan(&c.ID, &c.FirstName, &birthdate, &c.Gender, &c.Bio, &c.JobTitle, &c.City, &c.IsDemo, &distance); err != nil {
			return c, err
		}
		c.Age = AgeAt(birthdate, now)
		if distance != nil {
			approx := geo.ApproxDistanceKm(*distance)
			c.DistanceKm = &approx
		}
		return c, nil
	})
	if err != nil {
		return nil, err
	}

	photos, err := r.photosByUser(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	interests, err := r.interestsByUser(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	for i := range cards {
		cards[i].Photos = nonNil(photos[cards[i].ID])
		cards[i].Interests = nonNil(interests[cards[i].ID])
	}
	return cards, nil
}

// photosByUser returns photos keyed by user. Photo.URL temporarily holds the
// storage key; the service turns it into a signed URL.
func (r *PGRepository) photosByUser(ctx context.Context, userIDs []string) (map[string][]Photo, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT user_id, id, storage_key, width, height, position
		FROM photos WHERE user_id = ANY($1::uuid[])
		ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string][]Photo)
	for rows.Next() {
		var userID string
		var p Photo
		if err := rows.Scan(&userID, &p.ID, &p.URL, &p.Width, &p.Height, &p.Position); err != nil {
			return nil, err
		}
		out[userID] = append(out[userID], p)
	}
	return out, rows.Err()
}

func (r *PGRepository) interestsByUser(ctx context.Context, userIDs []string) (map[string][]Interest, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT ui.user_id, i.id, i.slug, i.label
		FROM user_interests ui JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = ANY($1::uuid[])
		ORDER BY ui.user_id, i.label
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string][]Interest)
	for rows.Next() {
		var userID string
		var i Interest
		if err := rows.Scan(&userID, &i.ID, &i.Slug, &i.Label); err != nil {
			return nil, err
		}
		out[userID] = append(out[userID], i)
	}
	return out, rows.Err()
}

func nonNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}
