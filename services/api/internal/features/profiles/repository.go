package profiles

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound        = errors.New("profile not found")
	ErrUnknownInterest = errors.New("unknown interest")
)

type Repository interface {
	GetProfile(ctx context.Context, userID string) (StoredProfile, error)
	UpsertProfile(ctx context.Context, userID string, p ValidProfile) error
	SetLocation(ctx context.Context, userID string, lat, lon float64) error
	ClearLocation(ctx context.Context, userID string) error
	SetVisibility(ctx context.Context, userID string, visible bool) error
	GetPreferences(ctx context.Context, userID string) (Preferences, bool, error)
	UpsertPreferences(ctx context.Context, userID string, p Preferences) error
	ListInterests(ctx context.Context) ([]Interest, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) GetProfile(ctx context.Context, userID string) (StoredProfile, error) {
	var p StoredProfile
	var height *int16
	err := r.db.QueryRow(ctx, `
		SELECT user_id, first_name, birthdate, gender, bio, city, job_title, height_cm,
		       relationship_goal, latitude IS NOT NULL, is_visible, updated_at
		FROM profiles
		WHERE user_id = $1
	`, userID).Scan(&p.UserID, &p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.City, &p.JobTitle,
		&height, &p.RelationshipGoal, &p.HasLocation, &p.IsVisible, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredProfile{}, ErrNotFound
	}
	if err != nil {
		return StoredProfile{}, err
	}
	if height != nil {
		h := int(*height)
		p.HeightCm = &h
	}

	interests, err := ListUserInterests(ctx, r.db, []string{userID})
	if err != nil {
		return StoredProfile{}, err
	}
	p.Interests = interests[userID]

	photos, err := ListUserPhotos(ctx, r.db, []string{userID})
	if err != nil {
		return StoredProfile{}, err
	}
	p.Photos = photos[userID]
	return p, nil
}

func (r *PGRepository) UpsertProfile(ctx context.Context, userID string, p ValidProfile) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var height any
	if p.HeightCm != nil {
		height = *p.HeightCm
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, city, job_title, height_cm, relationship_goal)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (user_id) DO UPDATE SET
			first_name = EXCLUDED.first_name,
			birthdate = EXCLUDED.birthdate,
			gender = EXCLUDED.gender,
			bio = EXCLUDED.bio,
			city = EXCLUDED.city,
			job_title = EXCLUDED.job_title,
			height_cm = EXCLUDED.height_cm,
			relationship_goal = EXCLUDED.relationship_goal,
			updated_at = NOW()
	`, userID, p.FirstName, p.Birthdate, p.Gender, p.Bio, p.City, p.JobTitle, height, p.RelationshipGoal); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if len(p.InterestIDs) > 0 {
		tag, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id)
			SELECT $1, i.id FROM interests i WHERE i.id = ANY($2)
		`, userID, p.InterestIDs)
		if err != nil {
			return err
		}
		if int(tag.RowsAffected()) != len(p.InterestIDs) {
			return ErrUnknownInterest
		}
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in) VALUES ($1, $2)
		ON CONFLICT (user_id) DO NOTHING
	`, userID, DefaultPreferences().InterestedIn); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) SetLocation(ctx context.Context, userID string, lat, lon float64) error {
	return r.execProfile(ctx, `
		UPDATE profiles SET latitude = $2, longitude = $3, location_updated_at = NOW(), updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lon)
}

func (r *PGRepository) ClearLocation(ctx context.Context, userID string) error {
	return r.execProfile(ctx, `
		UPDATE profiles SET latitude = NULL, longitude = NULL, location_updated_at = NULL, updated_at = NOW()
		WHERE user_id = $1
	`, userID)
}

func (r *PGRepository) SetVisibility(ctx context.Context, userID string, visible bool) error {
	return r.execProfile(ctx, `UPDATE profiles SET is_visible = $2, updated_at = NOW() WHERE user_id = $1`, userID, visible)
}

func (r *PGRepository) execProfile(ctx context.Context, sql string, args ...any) error {
	tag, err := r.db.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PGRepository) GetPreferences(ctx context.Context, userID string) (Preferences, bool, error) {
	var p Preferences
	var minAge, maxAge, dist int16
	err := r.db.QueryRow(ctx, `
		SELECT interested_in, min_age, max_age, max_distance_km FROM preferences WHERE user_id = $1
	`, userID).Scan(&p.InterestedIn, &minAge, &maxAge, &dist)
	if errors.Is(err, pgx.ErrNoRows) {
		return DefaultPreferences(), false, nil
	}
	if err != nil {
		return Preferences{}, false, err
	}
	p.MinAge, p.MaxAge, p.MaxDistanceKm = int(minAge), int(maxAge), int(dist)
	return p, true, nil
}

func (r *PGRepository) UpsertPreferences(ctx context.Context, userID string, p Preferences) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, min_age, max_age, max_distance_km)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE SET
			interested_in = EXCLUDED.interested_in,
			min_age = EXCLUDED.min_age,
			max_age = EXCLUDED.max_age,
			max_distance_km = EXCLUDED.max_distance_km,
			updated_at = NOW()
	`, userID, p.InterestedIn, p.MinAge, p.MaxAge, p.MaxDistanceKm)
	return err
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.db.Query(ctx, `SELECT id, slug, label FROM interests ORDER BY label`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Interest, error) {
		var i Interest
		err := row.Scan(&i.ID, &i.Slug, &i.Label)
		return i, err
	})
}

// Querier is satisfied by *pgxpool.Pool and pgx.Tx.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// ListUserInterests loads interests for many users in one query (no N+1).
func ListUserInterests(ctx context.Context, q Querier, userIDs []string) (map[string][]Interest, error) {
	out := make(map[string][]Interest, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := q.Query(ctx, `
		SELECT ui.user_id, i.id, i.slug, i.label
		FROM user_interests ui
		JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = ANY($1)
		ORDER BY i.label
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var uid string
		var i Interest
		if err := rows.Scan(&uid, &i.ID, &i.Slug, &i.Label); err != nil {
			return nil, err
		}
		out[uid] = append(out[uid], i)
	}
	return out, rows.Err()
}

// ListUserPhotos loads photos for many users in one query, ordered by position.
func ListUserPhotos(ctx context.Context, q Querier, userIDs []string) (map[string][]StoredPhoto, error) {
	out := make(map[string][]StoredPhoto, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := q.Query(ctx, `
		SELECT id, user_id, storage_key, position, width, height
		FROM photos
		WHERE user_id = ANY($1)
		ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p StoredPhoto
		var pos int16
		if err := rows.Scan(&p.ID, &p.UserID, &p.StorageKey, &pos, &p.Width, &p.Height); err != nil {
			return nil, err
		}
		p.Position = int(pos)
		out[p.UserID] = append(out[p.UserID], p)
	}
	return out, rows.Err()
}
