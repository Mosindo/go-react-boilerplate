package profiles

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrProfileNotFound = errors.New("profile not found")

// DistanceSQL returns a great-circle distance (km) expression between two
// profile aliases, NULL when either side has no location.
func DistanceSQL(a, b string) string {
	return fmt.Sprintf(`CASE WHEN %[1]s.latitude IS NULL OR %[2]s.latitude IS NULL THEN NULL ELSE
		6371 * 2 * asin(least(1, sqrt(
			power(sin(radians(%[2]s.latitude - %[1]s.latitude) / 2), 2) +
			cos(radians(%[1]s.latitude)) * cos(radians(%[2]s.latitude)) *
			power(sin(radians(%[2]s.longitude - %[1]s.longitude) / 2), 2)
		))) END`, a, b)
}

// BlockedEitherWaySQL is true when users $a and $b blocked one another.
func BlockedEitherWaySQL(a, b string) string {
	return fmt.Sprintf(`EXISTS (SELECT 1 FROM blocks bl WHERE (bl.blocker_id = %[1]s AND bl.blocked_id = %[2]s) OR (bl.blocker_id = %[2]s AND bl.blocked_id = %[1]s))`, a, b)
}

type ProfileFields struct {
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	Occupation       string
	RelationshipGoal string
	InterestedIn     []string
}

type Repository interface {
	GetProfile(ctx context.Context, userID string) (StoredProfile, error)
	UpsertProfile(ctx context.Context, userID string, fields ProfileFields, interestIDs []int16) error
	UpdatePreferences(ctx context.Context, userID string, prefs Preferences) error
	UpdatePrivacy(ctx context.Context, userID string, privacy Privacy) error
	UpdateLocation(ctx context.Context, userID string, lat, lon *float64, city string) error
	ListInterests(ctx context.Context) ([]Interest, error)
	InterestIDsBySlugs(ctx context.Context, slugs []string) ([]int16, error)
	InterestsByUsers(ctx context.Context, userIDs []string) (map[string][]Interest, error)
	PhotosByUsers(ctx context.Context, userIDs []string) (map[string][]StoredPhoto, error)
	GetVisibleCard(ctx context.Context, viewerID, targetID string) (CardRow, error)
}

type StoredPhoto struct {
	ID       string
	Position int
	Width    int
	Height   int
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) GetProfile(ctx context.Context, userID string) (StoredProfile, error) {
	var p StoredProfile
	err := r.db.QueryRow(ctx, `
		SELECT user_id, first_name, birthdate, gender, bio, occupation, relationship_goal, city,
		       latitude, longitude, interested_in, age_min, age_max, max_distance_km,
		       discoverable, show_distance
		FROM profiles WHERE user_id = $1
	`, userID).Scan(
		&p.UserID, &p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.Occupation, &p.RelationshipGoal, &p.City,
		&p.Latitude, &p.Longitude, &p.Preferences.InterestedIn, &p.Preferences.AgeMin, &p.Preferences.AgeMax,
		&p.Preferences.MaxDistanceKm, &p.Privacy.Discoverable, &p.Privacy.ShowDistance,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredProfile{}, ErrProfileNotFound
	}
	return p, err
}

func (r *PGRepository) UpsertProfile(ctx context.Context, userID string, f ProfileFields, interestIDs []int16) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, occupation, relationship_goal, interested_in)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (user_id) DO UPDATE SET
			first_name = EXCLUDED.first_name,
			gender = EXCLUDED.gender,
			bio = EXCLUDED.bio,
			occupation = EXCLUDED.occupation,
			relationship_goal = EXCLUDED.relationship_goal,
			interested_in = EXCLUDED.interested_in,
			updated_at = NOW()
	`, userID, f.FirstName, f.Birthdate, f.Gender, f.Bio, f.Occupation, f.RelationshipGoal, f.InterestedIn); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if len(interestIDs) > 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id)
			SELECT $1, unnest($2::smallint[])
		`, userID, interestIDs); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) exec(ctx context.Context, sql string, args ...any) error {
	tag, err := r.db.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}

func (r *PGRepository) UpdatePreferences(ctx context.Context, userID string, p Preferences) error {
	return r.exec(ctx, `
		UPDATE profiles SET interested_in = $2, age_min = $3, age_max = $4, max_distance_km = $5, updated_at = NOW()
		WHERE user_id = $1
	`, userID, p.InterestedIn, p.AgeMin, p.AgeMax, p.MaxDistanceKm)
}

func (r *PGRepository) UpdatePrivacy(ctx context.Context, userID string, p Privacy) error {
	return r.exec(ctx, `
		UPDATE profiles SET discoverable = $2, show_distance = $3, updated_at = NOW()
		WHERE user_id = $1
	`, userID, p.Discoverable, p.ShowDistance)
}

func (r *PGRepository) UpdateLocation(ctx context.Context, userID string, lat, lon *float64, city string) error {
	return r.exec(ctx, `
		UPDATE profiles
		SET latitude = $2, longitude = $3, city = $4,
		    location_updated_at = CASE WHEN $2::double precision IS NULL THEN NULL ELSE NOW() END,
		    updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lon, city)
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

func (r *PGRepository) InterestIDsBySlugs(ctx context.Context, slugs []string) ([]int16, error) {
	if len(slugs) == 0 {
		return nil, nil
	}
	rows, err := r.db.Query(ctx, `SELECT id FROM interests WHERE slug = ANY($1)`, slugs)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int16])
}

func (r *PGRepository) InterestsByUsers(ctx context.Context, userIDs []string) (map[string][]Interest, error) {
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

func (r *PGRepository) PhotosByUsers(ctx context.Context, userIDs []string) (map[string][]StoredPhoto, error) {
	out := make(map[string][]StoredPhoto, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT user_id, id, position, width, height
		FROM photos
		WHERE user_id = ANY($1::uuid[])
		ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var userID string
		var p StoredPhoto
		if err := rows.Scan(&userID, &p.ID, &p.Position, &p.Width, &p.Height); err != nil {
			return nil, err
		}
		out[userID] = append(out[userID], p)
	}
	return out, rows.Err()
}

// GetVisibleCard returns a profile only when the viewer may see it: no block in
// either direction and either an existing match or a discoverable, complete
// target profile.
func (r *PGRepository) GetVisibleCard(ctx context.Context, viewerID, targetID string) (CardRow, error) {
	var c CardRow
	err := r.db.QueryRow(ctx, `
		SELECT t.user_id, t.first_name, t.birthdate, t.gender, t.bio, t.occupation, t.relationship_goal, t.city,
		       `+DistanceSQL("v", "t")+`, t.show_distance
		FROM profiles t
		LEFT JOIN profiles v ON v.user_id = $1
		WHERE t.user_id = $2
		  AND NOT `+BlockedEitherWaySQL("$1::uuid", "t.user_id")+`
		  AND (
		    t.user_id = $1
		    OR EXISTS (
		      SELECT 1 FROM matches m
		      WHERE m.user_a_id = LEAST($1::uuid, t.user_id) AND m.user_b_id = GREATEST($1::uuid, t.user_id)
		    )
		    OR (t.discoverable AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = t.user_id))
		  )
	`, viewerID, targetID).Scan(&c.UserID, &c.FirstName, &c.Birthdate, &c.Gender, &c.Bio, &c.Occupation,
		&c.RelationshipGoal, &c.City, &c.DistanceKm, &c.ShowDistance)
	if errors.Is(err, pgx.ErrNoRows) {
		return CardRow{}, ErrProfileNotFound
	}
	return c, err
}
