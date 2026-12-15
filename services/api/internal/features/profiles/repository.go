package profiles

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoBirthdateLocked = errors.New("birthdate locked")

// DistanceSQL returns a haversine distance (km) expression between the
// coordinates of two table aliases, NULL when either side has no location.
func DistanceSQL(a, b string) string {
	return fmt.Sprintf(`CASE WHEN %[1]s.latitude IS NULL OR %[2]s.latitude IS NULL THEN NULL ELSE
		6371.0 * 2 * asin(sqrt(
			power(sin(radians(%[2]s.latitude - %[1]s.latitude) / 2), 2) +
			cos(radians(%[1]s.latitude)) * cos(radians(%[2]s.latitude)) *
			power(sin(radians(%[2]s.longitude - %[1]s.longitude) / 2), 2)
		)) END`, a, b)
}

type Repository interface {
	ListInterests(ctx context.Context) ([]Interest, error)
	GetOwnProfile(ctx context.Context, userID string) (StoredProfile, error)
	UpsertProfile(ctx context.Context, userID string, in ProfileInput) error
	UpdatePreferences(ctx context.Context, userID string, p Preferences) error
	UpdatePrivacy(ctx context.Context, userID string, p Privacy) error
	UpdateLocation(ctx context.Context, userID string, lat, lng *float64) error
	PhotosByUsers(ctx context.Context, userIDs []string) (map[string][]Photo, error)
	InterestsByUsers(ctx context.Context, userIDs []string) (map[string][]Interest, error)
	CardsByIDs(ctx context.Context, viewerID string, userIDs []string) ([]StoredCard, error)
	CanView(ctx context.Context, viewerID, targetID string) (bool, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.db.Query(ctx, `SELECT id, slug, label, category FROM interests ORDER BY category, label`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Interest, error) {
		var i Interest
		err := row.Scan(&i.ID, &i.Slug, &i.Label, &i.Category)
		return i, err
	})
}

func (r *PGRepository) GetOwnProfile(ctx context.Context, userID string) (StoredProfile, error) {
	var p StoredProfile
	var interestedIn []string
	var ageMin, ageMax, maxDist *int
	err := r.db.QueryRow(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city,
		       p.latitude IS NOT NULL, p.is_visible, p.show_distance, p.updated_at,
		       pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km
		FROM profiles p
		LEFT JOIN preferences pr ON pr.user_id = p.user_id
		WHERE p.user_id = $1
	`, userID).Scan(&p.UserID, &p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.JobTitle, &p.City,
		&p.HasLocation, &p.IsVisible, &p.ShowDistance, &p.UpdatedAt,
		&interestedIn, &ageMin, &ageMax, &maxDist)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StoredProfile{}, ErrProfileNotFound
		}
		return StoredProfile{}, err
	}
	if ageMin != nil && ageMax != nil && maxDist != nil {
		p.Preferences = &Preferences{InterestedIn: interestedIn, AgeMin: *ageMin, AgeMax: *ageMax, MaxDistanceKm: *maxDist}
	}
	return p, nil
}

func (r *PGRepository) UpsertProfile(ctx context.Context, userID string, in ProfileInput) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var birthdateChanged bool
	err = tx.QueryRow(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, city)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id) DO UPDATE SET
			first_name = EXCLUDED.first_name,
			gender = EXCLUDED.gender,
			bio = EXCLUDED.bio,
			job_title = EXCLUDED.job_title,
			city = EXCLUDED.city,
			updated_at = NOW()
		RETURNING birthdate <> $3::date
	`, userID, in.FirstName, in.Birthdate, in.Gender, in.Bio, in.JobTitle, in.City).Scan(&birthdateChanged)
	if err != nil {
		return err
	}
	if birthdateChanged {
		return errRepoBirthdateLocked
	}

	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if len(in.InterestIDs) > 0 {
		tag, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id)
			SELECT $1, id FROM interests WHERE id = ANY($2::int[])
		`, userID, in.InterestIDs)
		if err != nil {
			return err
		}
		if int(tag.RowsAffected()) != len(in.InterestIDs) {
			return ErrInvalidInterests
		}
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) UpdatePreferences(ctx context.Context, userID string, p Preferences) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, age_min, age_max, max_distance_km)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE SET
			interested_in = EXCLUDED.interested_in,
			age_min = EXCLUDED.age_min,
			age_max = EXCLUDED.age_max,
			max_distance_km = EXCLUDED.max_distance_km,
			updated_at = NOW()
	`, userID, p.InterestedIn, p.AgeMin, p.AgeMax, p.MaxDistanceKm)
	if isForeignKeyViolation(err) {
		return ErrProfileNotFound
	}
	return err
}

func (r *PGRepository) UpdatePrivacy(ctx context.Context, userID string, p Privacy) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE profiles SET is_visible = $2, show_distance = $3, updated_at = NOW()
		WHERE user_id = $1
	`, userID, p.IsVisible, p.ShowDistance)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}

func (r *PGRepository) UpdateLocation(ctx context.Context, userID string, lat, lng *float64) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE profiles
		SET latitude = $2, longitude = $3,
		    location_updated_at = CASE WHEN $2::double precision IS NULL THEN NULL ELSE NOW() END,
		    updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lng)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}

func (r *PGRepository) PhotosByUsers(ctx context.Context, userIDs []string) (map[string][]Photo, error) {
	out := make(map[string][]Photo, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT user_id, id, storage_key, position, width, height
		FROM photos
		WHERE user_id = ANY($1)
		ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var userID string
		var p Photo
		if err := rows.Scan(&userID, &p.ID, &p.StorageKey, &p.Position, &p.Width, &p.Height); err != nil {
			return nil, err
		}
		out[userID] = append(out[userID], p)
	}
	return out, rows.Err()
}

func (r *PGRepository) InterestsByUsers(ctx context.Context, userIDs []string) (map[string][]Interest, error) {
	out := make(map[string][]Interest, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT ui.user_id, i.id, i.slug, i.label, i.category
		FROM user_interests ui
		JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = ANY($1)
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

func (r *PGRepository) CardsByIDs(ctx context.Context, viewerID string, userIDs []string) ([]StoredCard, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city,
		       p.show_distance, u.is_demo, `+DistanceSQL("v", "p")+`
		FROM profiles p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN profiles v ON v.user_id = $1
		WHERE p.user_id = ANY($2)
	`, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (StoredCard, error) {
		var c StoredCard
		err := row.Scan(&c.UserID, &c.FirstName, &c.Birthdate, &c.Gender, &c.Bio, &c.JobTitle, &c.City, &c.ShowDistance, &c.IsDemo, &c.DistanceKm)
		return c, err
	})
}

// CanView: no block in either direction, and the target is either
// discoverable or matched with the viewer.
func (r *PGRepository) CanView(ctx context.Context, viewerID, targetID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $2
			  AND NOT EXISTS (
				SELECT 1 FROM blocks b
				WHERE (b.blocker_id = $1 AND b.blocked_id = $2) OR (b.blocker_id = $2 AND b.blocked_id = $1)
			  )
			  AND (
				(p.is_visible AND p.moderation_status = 'ok')
				OR EXISTS (
					SELECT 1 FROM matches m
					WHERE m.user_a_id = LEAST($1::uuid, $2::uuid) AND m.user_b_id = GREATEST($1::uuid, $2::uuid)
				)
			  )
		)
	`, viewerID, targetID).Scan(&ok)
	return ok, err
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}
