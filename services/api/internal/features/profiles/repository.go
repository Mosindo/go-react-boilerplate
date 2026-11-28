package profiles

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrProfileNotFound = errors.New("profile not found")

type ProfileWrite struct {
	FirstName   string
	Birthdate   *time.Time
	Gender      string
	Bio         string
	JobTitle    string
	City        string
	InterestIDs []int
}

type Repository interface {
	GetProfile(ctx context.Context, userID string) (Profile, error)
	SaveProfile(ctx context.Context, userID string, write ProfileWrite) error
	SavePreferences(ctx context.Context, userID string, prefs Preferences) error
	SaveLocation(ctx context.Context, userID string, lat, lng float64) error
	ListInterests(ctx context.Context) ([]Interest, error)
	CountInterests(ctx context.Context, ids []int) (int, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

func (r *PGRepository) GetProfile(ctx context.Context, userID string) (Profile, error) {
	var p Profile
	var gender *string
	var lat *float64
	err := r.dbPool.QueryRow(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city,
		       p.latitude, p.location_updated_at, p.is_complete, p.under_review,
		       pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km, pr.show_distance, pr.discoverable
		FROM profiles p
		JOIN preferences pr ON pr.user_id = p.user_id
		WHERE p.user_id = $1
	`, userID).Scan(
		&p.UserID, &p.FirstName, &p.Birthdate, &gender, &p.Bio, &p.JobTitle, &p.City,
		&lat, &p.LocationUpdatedAt, &p.IsComplete, &p.UnderReview,
		&p.Preferences.InterestedIn, &p.Preferences.AgeMin, &p.Preferences.AgeMax, &p.Preferences.MaxDistanceKm,
		&p.Preferences.ShowDistance, &p.Preferences.Discoverable,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Profile{}, ErrProfileNotFound
		}
		return Profile{}, err
	}
	if gender != nil {
		p.Gender = *gender
	}
	p.HasLocation = lat != nil

	rows, err := r.dbPool.Query(ctx, `
		SELECT id, storage_key, width, height, position FROM photos WHERE user_id = $1 ORDER BY position
	`, userID)
	if err != nil {
		return Profile{}, err
	}
	p.Photos, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Photo, error) {
		var ph Photo
		err := row.Scan(&ph.ID, &ph.StorageKey, &ph.Width, &ph.Height, &ph.Position)
		return ph, err
	})
	if err != nil {
		return Profile{}, err
	}

	rows, err = r.dbPool.Query(ctx, `
		SELECT i.id, i.slug, i.label, i.category
		FROM user_interests ui JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = $1
		ORDER BY i.label
	`, userID)
	if err != nil {
		return Profile{}, err
	}
	p.Interests, err = pgx.CollectRows(rows, scanInterest)
	if err != nil {
		return Profile{}, err
	}
	return p, nil
}

func (r *PGRepository) SaveProfile(ctx context.Context, userID string, w ProfileWrite) error {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var gender any
	if w.Gender != "" {
		gender = w.Gender
	}
	tag, err := tx.Exec(ctx, `
		UPDATE profiles
		SET first_name = $2, birthdate = $3, gender = $4, bio = $5, job_title = $6, city = $7, updated_at = NOW()
		WHERE user_id = $1
	`, userID, w.FirstName, w.Birthdate, gender, w.Bio, w.JobTitle, w.City)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	if w.InterestIDs != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
			return err
		}
		if len(w.InterestIDs) > 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO user_interests (user_id, interest_id)
				SELECT $1, unnest($2::smallint[])
				ON CONFLICT DO NOTHING
			`, userID, w.InterestIDs); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(ctx, `SELECT refresh_profile_completeness($1)`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) SavePreferences(ctx context.Context, userID string, p Preferences) error {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `
		UPDATE preferences
		SET interested_in = $2, age_min = $3, age_max = $4, max_distance_km = $5,
		    show_distance = $6, discoverable = $7, updated_at = NOW()
		WHERE user_id = $1
	`, userID, p.InterestedIn, p.AgeMin, p.AgeMax, p.MaxDistanceKm, p.ShowDistance, p.Discoverable)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	if _, err := tx.Exec(ctx, `SELECT refresh_profile_completeness($1)`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) SaveLocation(ctx context.Context, userID string, lat, lng float64) error {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `
		UPDATE profiles SET latitude = $2, longitude = $3, location_updated_at = NOW(), updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lng)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	if _, err := tx.Exec(ctx, `SELECT refresh_profile_completeness($1)`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.dbPool.Query(ctx, `SELECT id, slug, label, category FROM interests ORDER BY category, label`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanInterest)
}

func (r *PGRepository) CountInterests(ctx context.Context, ids []int) (int, error) {
	var count int
	err := r.dbPool.QueryRow(ctx, `SELECT COUNT(*) FROM interests WHERE id = ANY($1::smallint[])`, ids).Scan(&count)
	return count, err
}

func scanInterest(row pgx.CollectableRow) (Interest, error) {
	var i Interest
	err := row.Scan(&i.ID, &i.Slug, &i.Label, &i.Category)
	return i, err
}
