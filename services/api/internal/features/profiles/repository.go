package profiles

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound         = errors.New("profile not found")
	ErrProfileRequired  = errors.New("profile required")
	ErrBirthdateLocked  = errors.New("birthdate cannot be changed")
	errUnknownInterests = errors.New("unknown interests")
)

type storedOwn struct {
	Account     Account
	Profile     *OwnProfile
	Preferences *Preferences
}

type storedProfileUpdate struct {
	FirstName string
	Birthdate time.Time
	Gender    string
	Bio       string
	Interests []string
}

type storedPublic struct {
	ID             string
	FirstName      string
	Age            int
	Gender         string
	Bio            string
	City           *string
	DistanceKm     *float64
	InterestSlugs  []string
	InterestLabels []string
	IsDemo         bool
}

type Repository interface {
	GetOwn(ctx context.Context, userID string) (storedOwn, error)
	ListPhotos(ctx context.Context, userIDs []string) ([]StoredPhoto, error)
	UpsertProfile(ctx context.Context, userID string, in storedProfileUpdate) error
	UpsertPreferences(ctx context.Context, userID string, prefs Preferences) error
	UpdateLocation(ctx context.Context, userID string, lat, lng float64, city *string) error
	UpdatePrivacy(ctx context.Context, userID string, discoverable, showDistance bool) error
	ListInterests(ctx context.Context) ([]Interest, error)
	GetPublic(ctx context.Context, viewerID string, ids []string) ([]storedPublic, error)
	CanView(ctx context.Context, viewerID, targetID string) (bool, error)
	TouchActivity(ctx context.Context, userID string) error
}

type PGRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) *PGRepository {
	return &PGRepository{pool: pool}
}

func (r *PGRepository) GetOwn(ctx context.Context, userID string) (storedOwn, error) {
	var out storedOwn
	var (
		firstName, gender, bio        *string
		birthdate                     *time.Time
		age                           *int
		city                          *string
		hasLocation                   *bool
		discoverable, showDistance    *bool
		interestedIn                  []string
		minAge, maxAge, maxDistanceKm *int
		slugs, labels                 []string
	)
	err := r.pool.QueryRow(ctx, `
		SELECT u.id, u.email, u.created_at,
		       p.first_name, p.birthdate, date_part('year', age(p.birthdate))::int, p.gender, p.bio, p.city,
		       p.latitude IS NOT NULL, p.is_discoverable, p.show_distance,
		       pr.interested_in, pr.min_age, pr.max_age, pr.max_distance_km,
		       COALESCE(i.slugs, '{}'), COALESCE(i.labels, '{}')
		FROM users u
		LEFT JOIN profiles p ON p.user_id = u.id
		LEFT JOIN preferences pr ON pr.user_id = u.id
		LEFT JOIN LATERAL (
			SELECT array_agg(it.slug ORDER BY it.label) AS slugs, array_agg(it.label ORDER BY it.label) AS labels
			FROM user_interests ui JOIN interests it ON it.id = ui.interest_id
			WHERE ui.user_id = u.id
		) i ON TRUE
		WHERE u.id = $1
	`, userID).Scan(
		&out.Account.ID, &out.Account.Email, &out.Account.CreatedAt,
		&firstName, &birthdate, &age, &gender, &bio, &city,
		&hasLocation, &discoverable, &showDistance,
		&interestedIn, &minAge, &maxAge, &maxDistanceKm,
		&slugs, &labels,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return storedOwn{}, ErrNotFound
		}
		return storedOwn{}, err
	}
	if firstName != nil {
		out.Profile = &OwnProfile{
			FirstName:      *firstName,
			Birthdate:      birthdate.Format("2006-01-02"),
			Age:            *age,
			Gender:         *gender,
			Bio:            *bio,
			City:           city,
			HasLocation:    *hasLocation,
			IsDiscoverable: *discoverable,
			ShowDistance:   *showDistance,
			Interests:      zipInterests(slugs, labels),
		}
	}
	if minAge != nil {
		out.Preferences = &Preferences{
			InterestedIn:  interestedIn,
			MinAge:        *minAge,
			MaxAge:        *maxAge,
			MaxDistanceKm: *maxDistanceKm,
		}
	}
	return out, nil
}

func (r *PGRepository) ListPhotos(ctx context.Context, userIDs []string) ([]StoredPhoto, error) {
	if len(userIDs) == 0 {
		return []StoredPhoto{}, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, storage_key, position, width, height
		FROM photos
		WHERE user_id = ANY($1::uuid[])
		ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	photos := make([]StoredPhoto, 0)
	for rows.Next() {
		var p StoredPhoto
		if err := rows.Scan(&p.ID, &p.UserID, &p.StorageKey, &p.Position, &p.Width, &p.Height); err != nil {
			return nil, err
		}
		photos = append(photos, p)
	}
	return photos, rows.Err()
}

func (r *PGRepository) UpsertProfile(ctx context.Context, userID string, in storedProfileUpdate) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var existing *time.Time
	err = tx.QueryRow(ctx, `SELECT birthdate FROM profiles WHERE user_id = $1 FOR UPDATE`, userID).Scan(&existing)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if existing != nil && !existing.Equal(in.Birthdate) {
		return ErrBirthdateLocked
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE
		SET first_name = EXCLUDED.first_name,
		    gender = EXCLUDED.gender,
		    bio = EXCLUDED.bio,
		    updated_at = NOW()
	`, userID, in.FirstName, in.Birthdate, in.Gender, in.Bio); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if len(in.Interests) > 0 {
		tag, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id)
			SELECT $1, id FROM interests WHERE slug = ANY($2::text[])
		`, userID, in.Interests)
		if err != nil {
			return err
		}
		if int(tag.RowsAffected()) != len(in.Interests) {
			return errUnknownInterests
		}
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) UpsertPreferences(ctx context.Context, userID string, prefs Preferences) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, min_age, max_age, max_distance_km)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE
		SET interested_in = EXCLUDED.interested_in,
		    min_age = EXCLUDED.min_age,
		    max_age = EXCLUDED.max_age,
		    max_distance_km = EXCLUDED.max_distance_km,
		    updated_at = NOW()
	`, userID, prefs.InterestedIn, prefs.MinAge, prefs.MaxAge, prefs.MaxDistanceKm)
	return err
}

func (r *PGRepository) UpdateLocation(ctx context.Context, userID string, lat, lng float64, city *string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE profiles
		SET latitude = $2, longitude = $3, city = COALESCE($4, city), location_updated_at = NOW(), updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lng, city)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileRequired
	}
	return nil
}

func (r *PGRepository) UpdatePrivacy(ctx context.Context, userID string, discoverable, showDistance bool) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE profiles SET is_discoverable = $2, show_distance = $3, updated_at = NOW()
		WHERE user_id = $1
	`, userID, discoverable, showDistance)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileRequired
	}
	return nil
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.pool.Query(ctx, `SELECT slug, label FROM interests ORDER BY label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Interest, 0, 64)
	for rows.Next() {
		var i Interest
		if err := rows.Scan(&i.Slug, &i.Label); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func (r *PGRepository) GetPublic(ctx context.Context, viewerID string, ids []string) ([]storedPublic, error) {
	if len(ids) == 0 {
		return []storedPublic{}, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT p.user_id, p.first_name, date_part('year', age(p.birthdate))::int, p.gender, p.bio, p.city,
		       CASE WHEN p.show_distance THEN distance_km(v.latitude, v.longitude, p.latitude, p.longitude) END,
		       COALESCE(i.slugs, '{}'), COALESCE(i.labels, '{}'), u.is_demo
		FROM profiles p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN profiles v ON v.user_id = $1
		LEFT JOIN LATERAL (
			SELECT array_agg(it.slug ORDER BY it.label) AS slugs, array_agg(it.label ORDER BY it.label) AS labels
			FROM user_interests ui JOIN interests it ON it.id = ui.interest_id
			WHERE ui.user_id = p.user_id
		) i ON TRUE
		WHERE p.user_id = ANY($2::uuid[])
	`, viewerID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]storedPublic, 0, len(ids))
	for rows.Next() {
		var p storedPublic
		if err := rows.Scan(&p.ID, &p.FirstName, &p.Age, &p.Gender, &p.Bio, &p.City, &p.DistanceKm, &p.InterestSlugs, &p.InterestLabels, &p.IsDemo); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// CanView: no block in either direction, target has a profile, and the
// target is either discoverable, matched with the viewer, or has liked them.
func (r *PGRepository) CanView(ctx context.Context, viewerID, targetID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $2
			  AND NOT EXISTS (
				SELECT 1 FROM blocks b
				WHERE (b.blocker_id = $1 AND b.blocked_id = $2) OR (b.blocker_id = $2 AND b.blocked_id = $1)
			  )
			  AND (
				p.is_discoverable
				OR EXISTS (SELECT 1 FROM matches m WHERE m.user_a_id = LEAST($1::uuid, $2::uuid) AND m.user_b_id = GREATEST($1::uuid, $2::uuid))
				OR EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = $2 AND s.target_id = $1 AND s.direction = 'like')
			  )
		)
	`, viewerID, targetID).Scan(&ok)
	return ok, err
}

func (r *PGRepository) TouchActivity(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE profiles SET last_active_at = NOW()
		WHERE user_id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}

func zipInterests(slugs, labels []string) []Interest {
	out := make([]Interest, 0, len(slugs))
	for i := range slugs {
		if i < len(labels) {
			out = append(out, Interest{Slug: slugs[i], Label: labels[i]})
		}
	}
	return out
}
