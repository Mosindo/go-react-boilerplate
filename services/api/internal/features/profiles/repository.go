package profiles

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrRepositoryNotFound = errors.New("profile not found")

type StoredOwn struct {
	Profile     *OwnProfile
	BirthdateAt *time.Time
	Preferences *Preferences
	Photos      []StoredPhoto
	IsDemo      bool
}

type StoredPhoto struct {
	ID         string
	UserID     string
	StorageKey string
	Width      int
	Height     int
	Position   int
}

type StoredPublic struct {
	ID               string
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	JobTitle         string
	HeightCm         *int
	RelationshipGoal string
	City             string
	DistanceKm       *float64
	IsDemo           bool
}

type Repository interface {
	GetOwn(ctx context.Context, userID string) (StoredOwn, error)
	UpsertProfile(ctx context.Context, userID string, in ProfileInput) error
	UpdateLocation(ctx context.Context, userID string, lat, lng float64, city *string) error
	UpsertPreferences(ctx context.Context, userID string, p Preferences) error
	UpdatePrivacy(ctx context.Context, userID string, discoverable, showDistance *bool) error
	ListInterests(ctx context.Context) ([]Interest, error)
	CanView(ctx context.Context, viewerID, targetID string) (bool, error)
	LoadPublic(ctx context.Context, viewerID string, ids []string) ([]StoredPublic, error)
	LoadPhotos(ctx context.Context, ids []string, mainOnly bool) ([]StoredPhoto, error)
	LoadInterests(ctx context.Context, ids []string) (map[string][]Interest, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

var ErrBirthdateLocked = errors.New("birthdate cannot be changed")
var ErrUnknownInterest = errors.New("unknown interest")

func (r *PGRepository) GetOwn(ctx context.Context, userID string) (StoredOwn, error) {
	var out StoredOwn
	if err := r.db.QueryRow(ctx, `SELECT is_demo FROM users WHERE id = $1`, userID).Scan(&out.IsDemo); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StoredOwn{}, ErrRepositoryNotFound
		}
		return StoredOwn{}, err
	}

	var p OwnProfile
	var birthdate time.Time
	err := r.db.QueryRow(ctx, `
		SELECT first_name, birthdate, gender, bio, job_title, height_cm, relationship_goal, city,
		       latitude IS NOT NULL, discoverable, show_distance
		FROM profiles WHERE user_id = $1
	`, userID).Scan(&p.FirstName, &birthdate, &p.Gender, &p.Bio, &p.JobTitle, &p.HeightCm,
		&p.RelationshipGoal, &p.City, &p.HasLocation, &p.Discoverable, &p.ShowDistance)
	switch {
	case err == nil:
		p.Birthdate = birthdate.Format(DateLayout)
		out.Profile = &p
		out.BirthdateAt = &birthdate
		interests, err := r.LoadInterests(ctx, []string{userID})
		if err != nil {
			return StoredOwn{}, err
		}
		p.Interests = interests[userID]
		if p.Interests == nil {
			p.Interests = []Interest{}
		}
	case errors.Is(err, pgx.ErrNoRows):
	default:
		return StoredOwn{}, err
	}

	var prefs Preferences
	err = r.db.QueryRow(ctx, `
		SELECT interested_in, age_min, age_max, max_distance_km FROM preferences WHERE user_id = $1
	`, userID).Scan(&prefs.InterestedIn, &prefs.AgeMin, &prefs.AgeMax, &prefs.MaxDistanceKm)
	switch {
	case err == nil:
		out.Preferences = &prefs
	case errors.Is(err, pgx.ErrNoRows):
	default:
		return StoredOwn{}, err
	}

	photos, err := r.LoadPhotos(ctx, []string{userID}, false)
	if err != nil {
		return StoredOwn{}, err
	}
	out.Photos = photos
	return out, nil
}

func (r *PGRepository) UpsertProfile(ctx context.Context, userID string, in ProfileInput) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var existing *time.Time
	err = tx.QueryRow(ctx, `SELECT birthdate FROM profiles WHERE user_id = $1 FOR UPDATE`, userID).Scan(&existing)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if existing != nil && !existing.Equal(in.Birthdate) {
		return ErrBirthdateLocked
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, height_cm, relationship_goal, city)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (user_id) DO UPDATE SET
			first_name = EXCLUDED.first_name,
			gender = EXCLUDED.gender,
			bio = EXCLUDED.bio,
			job_title = EXCLUDED.job_title,
			height_cm = EXCLUDED.height_cm,
			relationship_goal = EXCLUDED.relationship_goal,
			city = EXCLUDED.city,
			updated_at = NOW()
	`, userID, in.FirstName, in.Birthdate, in.Gender, in.Bio, in.JobTitle, in.HeightCm, in.RelationshipGoal, in.City)
	if err != nil {
		return err
	}

	var ids []int32
	if len(in.InterestSlugs) > 0 {
		rows, err := tx.Query(ctx, `SELECT id FROM interests WHERE slug = ANY($1)`, in.InterestSlugs)
		if err != nil {
			return err
		}
		ids, err = pgx.CollectRows(rows, pgx.RowTo[int32])
		if err != nil {
			return err
		}
		if len(ids) != len(in.InterestSlugs) {
			return ErrUnknownInterest
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if len(ids) > 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id) SELECT $1, unnest($2::int[])
		`, userID, ids); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) UpdateLocation(ctx context.Context, userID string, lat, lng float64, city *string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE profiles
		SET latitude = $2, longitude = $3, city = COALESCE($4, city),
		    location_updated_at = NOW(), updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lng, city)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRepositoryNotFound
	}
	return nil
}

func (r *PGRepository) UpsertPreferences(ctx context.Context, userID string, p Preferences) error {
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
	return err
}

func (r *PGRepository) UpdatePrivacy(ctx context.Context, userID string, discoverable, showDistance *bool) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE profiles
		SET discoverable = COALESCE($2, discoverable),
		    show_distance = COALESCE($3, show_distance),
		    updated_at = NOW()
		WHERE user_id = $1
	`, userID, discoverable, showDistance)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRepositoryNotFound
	}
	return nil
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.db.Query(ctx, `SELECT slug, label, category FROM interests ORDER BY category, label`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Interest, error) {
		var i Interest
		err := row.Scan(&i.Slug, &i.Label, &i.Category)
		return i, err
	})
}

// CanView: a member can see a profile when nobody blocked anybody and either
// they are matched, or the target is publicly discoverable.
func (r *PGRepository) CanView(ctx context.Context, viewerID, targetID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $2
			  AND ($1 = $2 OR (
			    NOT EXISTS (
			      SELECT 1 FROM blocks b
			      WHERE (b.blocker_id = $1 AND b.blocked_id = $2) OR (b.blocker_id = $2 AND b.blocked_id = $1)
			    )
			    AND (
			      (p.discoverable AND NOT p.moderation_hidden)
			      OR EXISTS (
			        SELECT 1 FROM matches m
			        WHERE m.user_low_id = LEAST($1::uuid, $2::uuid) AND m.user_high_id = GREATEST($1::uuid, $2::uuid)
			      )
			    )
			  ))
		)
	`, viewerID, targetID).Scan(&ok)
	return ok, err
}

// LoadPublic returns public profile rows for ids, with the distance from the
// viewer when both have a location and the target allows it.
func (r *PGRepository) LoadPublic(ctx context.Context, viewerID string, ids []string) ([]StoredPublic, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.height_cm,
		       p.relationship_goal, p.city,
		       CASE WHEN p.show_distance AND p.latitude IS NOT NULL AND v.latitude IS NOT NULL
		            THEN 6371 * 2 * asin(sqrt(
		                 power(sin(radians(p.latitude - v.latitude) / 2), 2) +
		                 cos(radians(v.latitude)) * cos(radians(p.latitude)) *
		                 power(sin(radians(p.longitude - v.longitude) / 2), 2)))
		       END,
		       u.is_demo
		FROM profiles p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN profiles v ON v.user_id = $1
		WHERE p.user_id = ANY($2::uuid[])
	`, viewerID, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (StoredPublic, error) {
		var s StoredPublic
		err := row.Scan(&s.ID, &s.FirstName, &s.Birthdate, &s.Gender, &s.Bio, &s.JobTitle, &s.HeightCm,
			&s.RelationshipGoal, &s.City, &s.DistanceKm, &s.IsDemo)
		return s, err
	})
}

func (r *PGRepository) LoadPhotos(ctx context.Context, ids []string, mainOnly bool) ([]StoredPhoto, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query := `
		SELECT id, user_id, storage_key, width, height, position
		FROM photos WHERE user_id = ANY($1::uuid[])`
	if mainOnly {
		query += ` AND position = 0`
	}
	query += ` ORDER BY user_id, position`
	rows, err := r.db.Query(ctx, query, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (StoredPhoto, error) {
		var p StoredPhoto
		err := row.Scan(&p.ID, &p.UserID, &p.StorageKey, &p.Width, &p.Height, &p.Position)
		return p, err
	})
}

func (r *PGRepository) LoadInterests(ctx context.Context, ids []string) (map[string][]Interest, error) {
	out := map[string][]Interest{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT ui.user_id, i.slug, i.label, i.category
		FROM user_interests ui JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = ANY($1::uuid[])
		ORDER BY ui.user_id, i.label
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var userID string
		var i Interest
		if err := rows.Scan(&userID, &i.Slug, &i.Label, &i.Category); err != nil {
			return nil, err
		}
		out[userID] = append(out[userID], i)
	}
	return out, rows.Err()
}
