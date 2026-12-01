package profiles

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRepoNotFound        = errors.New("profile not found")
	ErrRepoUnknownInterest = errors.New("unknown interest")
)

type Repository interface {
	GetProfile(ctx context.Context, userID string) (storedProfile, error)
	UpsertProfile(ctx context.Context, userID string, in ProfileInput) error
	SetLocation(ctx context.Context, userID string, lat, lng *float64) error
	GetPreferences(ctx context.Context, userID string) (Preferences, bool, error)
	SavePreferences(ctx context.Context, userID string, p Preferences) error
	ListInterests(ctx context.Context) ([]Interest, error)
	LoadCards(ctx context.Context, viewerID string, userIDs []string) ([]storedCard, error)
	LoadPhotos(ctx context.Context, userIDs []string) ([]storedPhoto, error)
	LoadInterests(ctx context.Context, userIDs []string) (map[string][]Interest, error)
	CanView(ctx context.Context, viewerID, targetID string) (bool, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) GetProfile(ctx context.Context, userID string) (storedProfile, error) {
	var p storedProfile
	err := r.db.QueryRow(ctx, `
		SELECT first_name, birthdate, gender, bio, occupation, relationship_goal, city, latitude IS NOT NULL
		FROM profiles
		WHERE user_id = $1
	`, userID).Scan(&p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.Occupation, &p.RelationshipGoal, &p.City, &p.HasLocation)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedProfile{}, ErrRepoNotFound
	}
	return p, err
}

// UpsertProfile writes the profile, its interests and default preferences in
// one transaction. The birthdate is set on creation only: it cannot be
// changed afterwards to dodge age filters.
func (r *PGRepository) UpsertProfile(ctx context.Context, userID string, in ProfileInput) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, occupation, relationship_goal, city)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (user_id) DO UPDATE
		SET first_name = EXCLUDED.first_name,
		    gender = EXCLUDED.gender,
		    bio = EXCLUDED.bio,
		    occupation = EXCLUDED.occupation,
		    relationship_goal = EXCLUDED.relationship_goal,
		    city = EXCLUDED.city,
		    updated_at = NOW()
	`, userID, in.FirstName, in.Birthdate, in.Gender, in.Bio, in.Occupation, in.RelationshipGoal, in.City); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `INSERT INTO preferences (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`, userID); err != nil {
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
			return ErrRepoUnknownInterest
		}
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) SetLocation(ctx context.Context, userID string, lat, lng *float64) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE profiles
		SET latitude = $2,
		    longitude = $3,
		    location_updated_at = CASE WHEN $2::numeric IS NULL THEN NULL ELSE NOW() END,
		    updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lng)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRepoNotFound
	}
	return nil
}

func (r *PGRepository) GetPreferences(ctx context.Context, userID string) (Preferences, bool, error) {
	var p Preferences
	err := r.db.QueryRow(ctx, `
		SELECT interested_in, min_age, max_age, max_distance_km, discoverable, show_distance
		FROM preferences
		WHERE user_id = $1
	`, userID).Scan(&p.InterestedIn, &p.MinAge, &p.MaxAge, &p.MaxDistanceKm, &p.Discoverable, &p.ShowDistance)
	if errors.Is(err, pgx.ErrNoRows) {
		return DefaultPreferences(), false, nil
	}
	if err != nil {
		return Preferences{}, false, err
	}
	return p, true, nil
}

func (r *PGRepository) SavePreferences(ctx context.Context, userID string, p Preferences) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, min_age, max_age, max_distance_km, discoverable, show_distance, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		ON CONFLICT (user_id) DO UPDATE
		SET interested_in = EXCLUDED.interested_in,
		    min_age = EXCLUDED.min_age,
		    max_age = EXCLUDED.max_age,
		    max_distance_km = EXCLUDED.max_distance_km,
		    discoverable = EXCLUDED.discoverable,
		    show_distance = EXCLUDED.show_distance,
		    updated_at = NOW()
	`, userID, p.InterestedIn, p.MinAge, p.MaxAge, p.MaxDistanceKm, p.Discoverable, p.ShowDistance)
	return err
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.db.Query(ctx, `SELECT slug, label FROM interests ORDER BY label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Interest, 0, 40)
	for rows.Next() {
		var i Interest
		if err := rows.Scan(&i.Slug, &i.Label); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// LoadCards batch-loads public profile rows with the viewer-relative
// distance (great-circle, computed in SQL). Coordinates never leave the DB.
func (r *PGRepository) LoadCards(ctx context.Context, viewerID string, userIDs []string) ([]storedCard, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.occupation, p.relationship_goal, p.city,
		       CASE
		         WHEN COALESCE(pref.show_distance, TRUE)
		              AND v.latitude IS NOT NULL AND p.latitude IS NOT NULL
		         THEN 2 * 6371 * asin(sqrt(
		                power(sin(radians((p.latitude - v.latitude)::float8) / 2), 2) +
		                cos(radians(v.latitude::float8)) * cos(radians(p.latitude::float8)) *
		                power(sin(radians((p.longitude - v.longitude)::float8) / 2), 2)
		              ))
		       END
		FROM profiles p
		LEFT JOIN preferences pref ON pref.user_id = p.user_id
		LEFT JOIN profiles v ON v.user_id = $1
		WHERE p.user_id = ANY($2::uuid[])
	`, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]storedCard, 0, len(userIDs))
	for rows.Next() {
		var c storedCard
		if err := rows.Scan(&c.UserID, &c.FirstName, &c.Birthdate, &c.Gender, &c.Bio, &c.Occupation, &c.RelationshipGoal, &c.City, &c.DistanceKm); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *PGRepository) LoadPhotos(ctx context.Context, userIDs []string) ([]storedPhoto, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, width, height, position
		FROM photos
		WHERE user_id = ANY($1::uuid[])
		ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]storedPhoto, 0, len(userIDs)*2)
	for rows.Next() {
		var p storedPhoto
		if err := rows.Scan(&p.ID, &p.UserID, &p.Width, &p.Height, &p.Position); err != nil {
			return nil, err
		}
		out = append(out, p)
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
		JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = ANY($1::uuid[])
		ORDER BY i.label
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

// CanView: a full profile is visible when nobody blocked anybody and the
// target is either discoverable or already matched with the viewer.
func (r *PGRepository) CanView(ctx context.Context, viewerID, targetID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM profiles p
			LEFT JOIN preferences pref ON pref.user_id = p.user_id
			WHERE p.user_id = $2
			  AND NOT EXISTS (
			    SELECT 1 FROM blocks b
			    WHERE (b.blocker_id = $1 AND b.blocked_id = $2)
			       OR (b.blocker_id = $2 AND b.blocked_id = $1)
			  )
			  AND (
			    COALESCE(pref.discoverable, TRUE)
			    OR EXISTS (
			      SELECT 1 FROM matches m
			      WHERE m.user_low_id = LEAST($1::uuid, $2::uuid)
			        AND m.user_high_id = GREATEST($1::uuid, $2::uuid)
			    )
			  )
		)
	`, viewerID, targetID).Scan(&ok)
	return ok, err
}

// now is overridable in tests.
var now = time.Now
