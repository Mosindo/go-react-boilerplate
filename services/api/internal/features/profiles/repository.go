package profiles

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/platform/geo"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrRepositoryNotFound = errors.New("profile not found")

type StoredProfile struct {
	FirstName         string
	Birthdate         time.Time
	Gender            string
	Bio               string
	JobTitle          string
	City              string
	HasLocation       bool
	LocationUpdatedAt *time.Time
}

type StoredPhoto struct {
	ID       string
	UserID   string
	Position int
	Width    int
	Height   int
}

type Repository interface {
	ListInterests(ctx context.Context) ([]Interest, error)
	GetProfile(ctx context.Context, userID string) (*StoredProfile, error)
	GetPreferences(ctx context.Context, userID string) (Preferences, bool, error)
	UpsertProfile(ctx context.Context, userID string, in ProfileInput) error
	UpdatePreferences(ctx context.Context, userID string, prefs Preferences) error
	UpdateLocation(ctx context.Context, userID string, lat, lng float64) error
	ClearLocation(ctx context.Context, userID string) error
	GetVisibleCard(ctx context.Context, viewerID, targetID string) (Card, error)
	LoadPhotos(ctx context.Context, userIDs []string) (map[string][]StoredPhoto, error)
	LoadInterests(ctx context.Context, userIDs []string) (map[string][]Interest, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.db.Query(ctx, `SELECT slug, label FROM interests ORDER BY sort_order, slug`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Interest, error) {
		var i Interest
		return i, row.Scan(&i.Slug, &i.Label)
	})
}

func (r *PGRepository) GetProfile(ctx context.Context, userID string) (*StoredProfile, error) {
	var p StoredProfile
	err := r.db.QueryRow(ctx, `
		SELECT first_name, birthdate, gender, bio, job_title, city, latitude IS NOT NULL, location_updated_at
		FROM profiles WHERE user_id = $1
	`, userID).Scan(&p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.JobTitle, &p.City, &p.HasLocation, &p.LocationUpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PGRepository) GetPreferences(ctx context.Context, userID string) (Preferences, bool, error) {
	var p Preferences
	err := r.db.QueryRow(ctx, `
		SELECT interested_in, age_min, age_max, max_distance_km, is_discoverable, show_distance
		FROM preferences WHERE user_id = $1
	`, userID).Scan(&p.InterestedIn, &p.AgeMin, &p.AgeMax, &p.MaxDistanceKm, &p.IsDiscoverable, &p.ShowDistance)
	if errors.Is(err, pgx.ErrNoRows) {
		return DefaultPreferences(), false, nil
	}
	return p, err == nil, err
}

func (r *PGRepository) UpsertProfile(ctx context.Context, userID string, in ProfileInput) error {
	tx, err := r.db.Begin(ctx)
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
			city = EXCLUDED.city,
			updated_at = NOW()
	`, userID, in.FirstName, in.Birthdate, in.Gender, in.Bio, in.JobTitle, in.City); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO preferences (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if len(in.Interests) > 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_slug)
			SELECT $1, slug FROM interests WHERE slug = ANY($2)
		`, userID, in.Interests); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) UpdatePreferences(ctx context.Context, userID string, p Preferences) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, age_min, age_max, max_distance_km, is_discoverable, show_distance)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id) DO UPDATE SET
			interested_in = EXCLUDED.interested_in,
			age_min = EXCLUDED.age_min,
			age_max = EXCLUDED.age_max,
			max_distance_km = EXCLUDED.max_distance_km,
			is_discoverable = EXCLUDED.is_discoverable,
			show_distance = EXCLUDED.show_distance,
			updated_at = NOW()
	`, userID, p.InterestedIn, p.AgeMin, p.AgeMax, p.MaxDistanceKm, p.IsDiscoverable, p.ShowDistance)
	return err
}

func (r *PGRepository) UpdateLocation(ctx context.Context, userID string, lat, lng float64) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE profiles SET latitude = $2, longitude = $3, location_updated_at = NOW(), updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lng)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrRepositoryNotFound
	}
	return err
}

func (r *PGRepository) ClearLocation(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE profiles SET latitude = NULL, longitude = NULL, location_updated_at = NULL, updated_at = NOW()
		WHERE user_id = $1
	`, userID)
	return err
}

// GetVisibleCard returns the target's card only when the viewer is allowed to
// see it: no block in either direction, and either an existing match or a
// complete, discoverable target profile.
func (r *PGRepository) GetVisibleCard(ctx context.Context, viewerID, targetID string) (Card, error) {
	var c Card
	err := r.db.QueryRow(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city,
		       u.is_demo, pr.show_distance,
		       CASE WHEN v.latitude IS NOT NULL AND p.latitude IS NOT NULL
		            THEN `+geo.HaversineSQL("v.latitude", "v.longitude", "p.latitude", "p.longitude")+` END
		FROM profiles p
		JOIN users u ON u.id = p.user_id
		JOIN preferences pr ON pr.user_id = p.user_id
		LEFT JOIN profiles v ON v.user_id = $1
		WHERE p.user_id = $2
		  AND (
		    p.user_id = $1
		    OR (
		      NOT EXISTS (
		        SELECT 1 FROM blocks b
		        WHERE (b.blocker_id = $1 AND b.blocked_id = $2) OR (b.blocker_id = $2 AND b.blocked_id = $1)
		      )
		      AND (
		        EXISTS (
		          SELECT 1 FROM matches m
		          WHERE m.user_a_id = LEAST($1::uuid, $2::uuid) AND m.user_b_id = GREATEST($1::uuid, $2::uuid)
		        )
		        OR (
		          pr.is_discoverable
		          AND cardinality(pr.interested_in) > 0
		          AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
		        )
		      )
		    )
		  )
	`, viewerID, targetID).Scan(&c.UserID, &c.FirstName, &c.Birthdate, &c.Gender, &c.Bio, &c.JobTitle, &c.City, &c.IsDemo, &c.ShowDistance, &c.DistanceKm)
	if errors.Is(err, pgx.ErrNoRows) {
		return Card{}, ErrRepositoryNotFound
	}
	return c, err
}

func (r *PGRepository) LoadPhotos(ctx context.Context, userIDs []string) (map[string][]StoredPhoto, error) {
	out := make(map[string][]StoredPhoto, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, position, width, height
		FROM photos WHERE user_id = ANY($1::uuid[])
		ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p StoredPhoto
		if err := rows.Scan(&p.ID, &p.UserID, &p.Position, &p.Width, &p.Height); err != nil {
			return nil, err
		}
		out[p.UserID] = append(out[p.UserID], p)
	}
	return out, rows.Err()
}

func (r *PGRepository) LoadInterests(ctx context.Context, userIDs []string) (map[string][]Interest, error) {
	out := make(map[string][]Interest, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT ui.user_id, i.slug, i.label
		FROM user_interests ui
		JOIN interests i ON i.slug = ui.interest_slug
		WHERE ui.user_id = ANY($1::uuid[])
		ORDER BY ui.user_id, i.sort_order
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var userID string
		var i Interest
		if err := rows.Scan(&userID, &i.Slug, &i.Label); err != nil {
			return nil, err
		}
		out[userID] = append(out[userID], i)
	}
	return out, rows.Err()
}
