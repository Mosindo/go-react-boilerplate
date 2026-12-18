package profiles

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrProfileNotFound = errors.New("profile not found")

type Repository interface {
	GetProfile(ctx context.Context, userID string) (storedProfile, error)
	UpsertProfile(ctx context.Context, userID string, rec profileRecord) error
	UpdatePreferences(ctx context.Context, userID string, prefs Preferences) error
	UpdatePrivacy(ctx context.Context, userID string, isVisible, showDistance bool) error
	SetLocation(ctx context.Context, userID string, lat, lng float64, city *string) error
	ClearLocation(ctx context.Context, userID string) error
	ListInterests(ctx context.Context) ([]Interest, error)
	InterestsByUser(ctx context.Context, userIDs []string) (map[string][]Interest, error)
	PhotosByUser(ctx context.Context, userIDs []string) (map[string][]storedPhoto, error)
	Cards(ctx context.Context, viewerID string, userIDs []string) ([]storedCard, error)
	CanView(ctx context.Context, viewerID, targetID string) (bool, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

func (r *PGRepository) GetProfile(ctx context.Context, userID string) (storedProfile, error) {
	var p storedProfile
	err := r.dbPool.QueryRow(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city,
		       p.latitude IS NOT NULL, p.is_visible, p.show_distance, p.updated_at,
		       COALESCE(pr.interested_in, ARRAY['woman','man','nonbinary']::text[]),
		       COALESCE(pr.min_age, 18), COALESCE(pr.max_age, 99), COALESCE(pr.max_distance_km, 50)
		FROM profiles p
		LEFT JOIN preferences pr ON pr.user_id = p.user_id
		WHERE p.user_id = $1
	`, userID).Scan(
		&p.UserID, &p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.JobTitle, &p.City,
		&p.HasLocation, &p.IsVisible, &p.ShowDistance, &p.UpdatedAt,
		&p.Preferences.InterestedIn, &p.Preferences.MinAge, &p.Preferences.MaxAge, &p.Preferences.MaxDistanceKm,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedProfile{}, ErrProfileNotFound
	}
	return p, err
}

func (r *PGRepository) UpsertProfile(ctx context.Context, userID string, rec profileRecord) error {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if len(rec.InterestIDs) > 0 {
		var known int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM interests WHERE id = ANY($1)`, rec.InterestIDs).Scan(&known); err != nil {
			return err
		}
		if known != len(rec.InterestIDs) {
			return ErrUnknownInterest
		}
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, city)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id) DO UPDATE
		SET first_name = EXCLUDED.first_name,
		    birthdate = EXCLUDED.birthdate,
		    gender = EXCLUDED.gender,
		    bio = EXCLUDED.bio,
		    job_title = EXCLUDED.job_title,
		    city = EXCLUDED.city,
		    updated_at = NOW()
	`, userID, rec.FirstName, rec.Birthdate, rec.Gender, rec.Bio, rec.JobTitle, rec.City); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO preferences (user_id) VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`, userID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if len(rec.InterestIDs) > 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id)
			SELECT $1, unnest($2::smallint[])
		`, userID, rec.InterestIDs); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *PGRepository) UpdatePreferences(ctx context.Context, userID string, prefs Preferences) error {
	tag, err := r.dbPool.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, min_age, max_age, max_distance_km, updated_at)
		SELECT p.user_id, $2, $3, $4, $5, NOW()
		FROM profiles p
		WHERE p.user_id = $1
		ON CONFLICT (user_id) DO UPDATE
		SET interested_in = EXCLUDED.interested_in,
		    min_age = EXCLUDED.min_age,
		    max_age = EXCLUDED.max_age,
		    max_distance_km = EXCLUDED.max_distance_km,
		    updated_at = NOW()
	`, userID, prefs.InterestedIn, prefs.MinAge, prefs.MaxAge, prefs.MaxDistanceKm)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}

func (r *PGRepository) UpdatePrivacy(ctx context.Context, userID string, isVisible, showDistance bool) error {
	return r.execProfileUpdate(ctx, `
		UPDATE profiles
		SET is_visible = $2, show_distance = $3, updated_at = NOW()
		WHERE user_id = $1
	`, userID, isVisible, showDistance)
}

func (r *PGRepository) SetLocation(ctx context.Context, userID string, lat, lng float64, city *string) error {
	return r.execProfileUpdate(ctx, `
		UPDATE profiles
		SET latitude = $2,
		    longitude = $3,
		    city = COALESCE($4, city),
		    location_updated_at = NOW(),
		    updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lng, city)
}

func (r *PGRepository) ClearLocation(ctx context.Context, userID string) error {
	return r.execProfileUpdate(ctx, `
		UPDATE profiles
		SET latitude = NULL, longitude = NULL, location_updated_at = NULL, updated_at = NOW()
		WHERE user_id = $1
	`, userID)
}

func (r *PGRepository) execProfileUpdate(ctx context.Context, sql string, args ...any) error {
	tag, err := r.dbPool.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.dbPool.Query(ctx, `SELECT id, slug, label, category FROM interests ORDER BY category, label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Interest, 0, 48)
	for rows.Next() {
		var i Interest
		if err := rows.Scan(&i.ID, &i.Slug, &i.Label, &i.Category); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

func (r *PGRepository) InterestsByUser(ctx context.Context, userIDs []string) (map[string][]Interest, error) {
	out := make(map[string][]Interest, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.dbPool.Query(ctx, `
		SELECT ui.user_id, i.id, i.slug, i.label, i.category
		FROM user_interests ui
		JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = ANY($1::uuid[])
		ORDER BY ui.user_id, i.label
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var userID string
		var i Interest
		if err := rows.Scan(&userID, &i.ID, &i.Slug, &i.Label, &i.Category); err != nil {
			return nil, err
		}
		out[userID] = append(out[userID], i)
	}
	return out, rows.Err()
}

func (r *PGRepository) PhotosByUser(ctx context.Context, userIDs []string) (map[string][]storedPhoto, error) {
	out := make(map[string][]storedPhoto, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.dbPool.Query(ctx, `
		SELECT id, user_id, position
		FROM photos
		WHERE user_id = ANY($1::uuid[])
		ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p storedPhoto
		if err := rows.Scan(&p.ID, &p.UserID, &p.Position); err != nil {
			return nil, err
		}
		out[p.UserID] = append(out[p.UserID], p)
	}
	return out, rows.Err()
}

// Cards loads public profile data. The distance is only computed when both
// members have a location and both allow distance display.
func (r *PGRepository) Cards(ctx context.Context, viewerID string, userIDs []string) ([]storedCard, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	rows, err := r.dbPool.Query(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city, u.is_demo,
		       CASE
		         WHEN p.show_distance AND v.show_distance AND p.latitude IS NOT NULL AND v.latitude IS NOT NULL
		           THEN distance_km(v.latitude, v.longitude, p.latitude, p.longitude)
		       END
		FROM profiles p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN profiles v ON v.user_id = $1
		WHERE p.user_id = ANY($2::uuid[])
	`, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cards := make([]storedCard, 0, len(userIDs))
	for rows.Next() {
		var c storedCard
		if err := rows.Scan(&c.UserID, &c.FirstName, &c.Birthdate, &c.Gender, &c.Bio, &c.JobTitle, &c.City, &c.IsDemo, &c.DistanceKm); err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}

// CanView: the target has a profile, nobody blocked anybody, and the target is
// either visible in discovery or currently matched with the viewer.
func (r *PGRepository) CanView(ctx context.Context, viewerID, targetID string) (bool, error) {
	var ok bool
	err := r.dbPool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM profiles p
			WHERE p.user_id = $2
			  AND NOT EXISTS (
			    SELECT 1 FROM blocks b
			    WHERE (b.blocker_id = $1 AND b.blocked_id = $2)
			       OR (b.blocker_id = $2 AND b.blocked_id = $1)
			  )
			  AND (
			    p.is_visible
			    OR EXISTS (
			      SELECT 1 FROM matches m
			      WHERE m.ended_at IS NULL
			        AND m.user_a_id = LEAST($1::uuid, $2::uuid)
			        AND m.user_b_id = GREATEST($1::uuid, $2::uuid)
			    )
			  )
		)
	`, viewerID, targetID).Scan(&ok)
	return ok, err
}
