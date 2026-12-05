package profiles

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoNotFound = errors.New("not found")

type Repository interface {
	ListInterests(ctx context.Context) ([]Interest, error)
	ResolveInterestIDs(ctx context.Context, slugs []string) ([]int16, error)
	GetProfile(ctx context.Context, userID string) (*storedProfile, error)
	GetPreferences(ctx context.Context, userID string) (*Preferences, error)
	ListPhotos(ctx context.Context, userIDs []string) ([]storedPhoto, error)
	UpsertProfile(ctx context.Context, userID string, in ProfileInput, birthdate time.Time, interestIDs []int16) error
	UpsertPreferences(ctx context.Context, userID string, p Preferences) error
	SetLocation(ctx context.Context, userID string, lat, lng *float64) error
	UpdateSettings(ctx context.Context, userID string, discoverable, showDistance *bool) error
	LoadCards(ctx context.Context, viewerID string, userIDs []string) ([]storedCard, error)
	CanView(ctx context.Context, viewerID, targetID string) (bool, error)
	IsComplete(ctx context.Context, userID string) (bool, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.db.Query(ctx, `SELECT slug, label FROM interests ORDER BY label`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Interest, error) {
		var i Interest
		err := row.Scan(&i.Slug, &i.Label)
		return i, err
	})
}

func (r *PGRepository) ResolveInterestIDs(ctx context.Context, slugs []string) ([]int16, error) {
	rows, err := r.db.Query(ctx, `SELECT id FROM interests WHERE slug = ANY($1)`, slugs)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int16])
}

func (r *PGRepository) GetProfile(ctx context.Context, userID string) (*storedProfile, error) {
	var p storedProfile
	var slugs, labels []string
	err := r.db.QueryRow(ctx, `
		SELECT p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city,
		       p.latitude IS NOT NULL, p.is_discoverable, p.show_distance,
		       COALESCE(array_agg(i.slug ORDER BY i.label) FILTER (WHERE i.id IS NOT NULL), '{}'),
		       COALESCE(array_agg(i.label ORDER BY i.label) FILTER (WHERE i.id IS NOT NULL), '{}')
		FROM profiles p
		LEFT JOIN user_interests ui ON ui.user_id = p.user_id
		LEFT JOIN interests i ON i.id = ui.interest_id
		WHERE p.user_id = $1
		GROUP BY p.user_id
	`, userID).Scan(&p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.JobTitle, &p.City,
		&p.HasLocation, &p.Discoverable, &p.ShowDistance, &slugs, &labels)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.Interests = zipInterests(slugs, labels)
	return &p, nil
}

func (r *PGRepository) GetPreferences(ctx context.Context, userID string) (*Preferences, error) {
	var p Preferences
	var ageMin, ageMax, dist int16
	err := r.db.QueryRow(ctx, `
		SELECT interested_in, age_min, age_max, max_distance_km FROM preferences WHERE user_id = $1
	`, userID).Scan(&p.InterestedIn, &ageMin, &ageMax, &dist)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.AgeMin, p.AgeMax, p.MaxDistanceKm = int(ageMin), int(ageMax), int(dist)
	return &p, nil
}

func (r *PGRepository) ListPhotos(ctx context.Context, userIDs []string) ([]storedPhoto, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, storage_key, width, height, position
		FROM photos WHERE user_id = ANY($1)
		ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (storedPhoto, error) {
		var p storedPhoto
		var position int16
		err := row.Scan(&p.ID, &p.UserID, &p.StorageKey, &p.Width, &p.Height, &position)
		p.Position = int(position)
		return p, err
	})
}

func (r *PGRepository) UpsertProfile(ctx context.Context, userID string, in ProfileInput, birthdate time.Time, interestIDs []int16) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, city)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (user_id) DO UPDATE SET
				first_name = EXCLUDED.first_name,
				gender = EXCLUDED.gender,
				bio = EXCLUDED.bio,
				job_title = EXCLUDED.job_title,
				city = EXCLUDED.city,
				updated_at = NOW()
		`, userID, in.FirstName, birthdate, in.Gender, in.Bio, in.JobTitle, in.City); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
			return err
		}
		if len(interestIDs) > 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO user_interests (user_id, interest_id)
				SELECT $1, unnest($2::SMALLINT[])
			`, userID, interestIDs); err != nil {
				return err
			}
		}
		return nil
	})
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

func (r *PGRepository) SetLocation(ctx context.Context, userID string, lat, lng *float64) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE profiles
		SET latitude = $2, longitude = $3,
		    location_updated_at = CASE WHEN $2::DOUBLE PRECISION IS NULL THEN NULL ELSE NOW() END,
		    updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lng)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errRepoNotFound
	}
	return nil
}

func (r *PGRepository) UpdateSettings(ctx context.Context, userID string, discoverable, showDistance *bool) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE profiles
		SET is_discoverable = COALESCE($2, is_discoverable),
		    show_distance = COALESCE($3, show_distance),
		    updated_at = NOW()
		WHERE user_id = $1
	`, userID, discoverable, showDistance)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errRepoNotFound
	}
	return nil
}

// LoadCards batch-loads public profile data for several users in one query
// (no N+1). Distance is computed from the viewer's coarse location and only
// when the target allows it.
func (r *PGRepository) LoadCards(ctx context.Context, viewerID string, userIDs []string) ([]storedCard, error) {
	rows, err := r.db.Query(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city, u.is_demo,
		       CASE WHEN p.show_distance AND p.latitude IS NOT NULL AND v.latitude IS NOT NULL
		            THEN haversine_km(v.latitude, v.longitude, p.latitude, p.longitude) END,
		       COALESCE(array_agg(i.slug ORDER BY i.label) FILTER (WHERE i.id IS NOT NULL), '{}'),
		       COALESCE(array_agg(i.label ORDER BY i.label) FILTER (WHERE i.id IS NOT NULL), '{}')
		FROM profiles p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN profiles v ON v.user_id = $1
		LEFT JOIN user_interests ui ON ui.user_id = p.user_id
		LEFT JOIN interests i ON i.id = ui.interest_id
		WHERE p.user_id = ANY($2)
		GROUP BY p.user_id, u.is_demo, v.latitude, v.longitude
	`, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (storedCard, error) {
		var c storedCard
		var slugs, labels []string
		err := row.Scan(&c.UserID, &c.FirstName, &c.Birthdate, &c.Gender, &c.Bio, &c.JobTitle, &c.City,
			&c.IsDemo, &c.DistanceKm, &slugs, &labels)
		c.Interests = zipInterests(slugs, labels)
		return c, err
	})
}

// CanView: a profile is visible when neither user blocked the other, and the
// target either is an active discoverable profile or is matched with the viewer.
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
				(p.is_discoverable AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id))
				OR EXISTS (
					SELECT 1 FROM matches m
					WHERE m.user_low_id = LEAST($1::UUID, $2::UUID) AND m.user_high_id = GREATEST($1::UUID, $2::UUID)
				)
			  )
		)
	`, viewerID, targetID).Scan(&ok)
	return ok, err
}

// IsComplete reports whether onboarding is done: profile, preferences and at
// least one photo.
func (r *PGRepository) IsComplete(ctx context.Context, userID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM profiles WHERE user_id = $1)
		   AND EXISTS (SELECT 1 FROM preferences WHERE user_id = $1)
		   AND EXISTS (SELECT 1 FROM photos WHERE user_id = $1)
	`, userID).Scan(&ok)
	return ok, err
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
