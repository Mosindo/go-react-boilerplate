package profiles

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProfileFields struct {
	FirstName string
	Birthdate time.Time
	Gender    string
	Bio       string
	City      string
}

type Repository interface {
	ListInterests(ctx context.Context) ([]Interest, error)
	Get(ctx context.Context, userID string) (StoredProfile, error)
	GetMany(ctx context.Context, userIDs []string) (map[string]StoredProfile, error)
	InterestsByUsers(ctx context.Context, userIDs []string) (map[string][]Interest, error)
	Upsert(ctx context.Context, userID string, fields ProfileFields, interestIDs []int, defaults Preferences) error
	UpdatePreferences(ctx context.Context, userID string, prefs Preferences) error
	UpdatePrivacy(ctx context.Context, userID string, privacy Privacy) error
	SetLocation(ctx context.Context, userID string, lat, lng *float64) error
	CanView(ctx context.Context, viewerID, targetID string) (bool, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

const storedColumns = `
	p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.city,
	p.latitude::float8, p.longitude::float8, p.is_visible, p.show_distance, u.is_demo,
	pr.interested_in, pr.min_age, pr.max_age, pr.max_distance_km`

const storedFrom = `
	FROM profiles p
	JOIN users u ON u.id = p.user_id
	JOIN preferences pr ON pr.user_id = p.user_id`

func scanStored(row pgx.Row) (StoredProfile, error) {
	var s StoredProfile
	err := row.Scan(&s.UserID, &s.FirstName, &s.Birthdate, &s.Gender, &s.Bio, &s.City,
		&s.Latitude, &s.Longitude, &s.IsVisible, &s.ShowDistance, &s.IsDemo,
		&s.Preferences.InterestedIn, &s.Preferences.MinAge, &s.Preferences.MaxAge, &s.Preferences.MaxDistanceKm)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredProfile{}, ErrProfileNotFound
	}
	return s, err
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.dbPool.Query(ctx, `SELECT id, slug, label FROM interests ORDER BY label`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Interest])
}

func (r *PGRepository) Get(ctx context.Context, userID string) (StoredProfile, error) {
	return scanStored(r.dbPool.QueryRow(ctx, `SELECT `+storedColumns+storedFrom+` WHERE p.user_id = $1`, userID))
}

func (r *PGRepository) GetMany(ctx context.Context, userIDs []string) (map[string]StoredProfile, error) {
	out := make(map[string]StoredProfile, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.dbPool.Query(ctx, `SELECT `+storedColumns+storedFrom+` WHERE p.user_id = ANY($1::uuid[])`, userIDs)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (StoredProfile, error) { return scanStored(row) })
	if err != nil {
		return nil, err
	}
	for _, s := range list {
		out[s.UserID] = s
	}
	return out, nil
}

func (r *PGRepository) InterestsByUsers(ctx context.Context, userIDs []string) (map[string][]Interest, error) {
	out := make(map[string][]Interest, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.dbPool.Query(ctx, `
		SELECT ui.user_id, i.id, i.slug, i.label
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
		var in Interest
		if err := rows.Scan(&userID, &in.ID, &in.Slug, &in.Label); err != nil {
			return nil, err
		}
		out[userID] = append(out[userID], in)
	}
	return out, rows.Err()
}

func (r *PGRepository) Upsert(ctx context.Context, userID string, f ProfileFields, interestIDs []int, defaults Preferences) error {
	return pgx.BeginFunc(ctx, r.dbPool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, city)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (user_id) DO UPDATE
			SET first_name = EXCLUDED.first_name,
			    birthdate = EXCLUDED.birthdate,
			    gender = EXCLUDED.gender,
			    bio = EXCLUDED.bio,
			    city = EXCLUDED.city,
			    updated_at = NOW()
		`, userID, f.FirstName, f.Birthdate, f.Gender, f.Bio, f.City); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO preferences (user_id, interested_in, min_age, max_age, max_distance_km)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (user_id) DO NOTHING
		`, userID, defaults.InterestedIn, defaults.MinAge, defaults.MaxAge, defaults.MaxDistanceKm); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
			return err
		}
		if len(interestIDs) == 0 {
			return nil
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id)
			SELECT $1, i.id FROM interests i WHERE i.id = ANY($2::smallint[])
		`, userID, interestIDs)
		if err != nil {
			return err
		}
		if int(tag.RowsAffected()) != len(interestIDs) {
			return ErrUnknownInterest
		}
		return nil
	})
}

func (r *PGRepository) UpdatePreferences(ctx context.Context, userID string, p Preferences) error {
	tag, err := r.dbPool.Exec(ctx, `
		UPDATE preferences
		SET interested_in = $2, min_age = $3, max_age = $4, max_distance_km = $5, updated_at = NOW()
		WHERE user_id = $1
	`, userID, p.InterestedIn, p.MinAge, p.MaxAge, p.MaxDistanceKm)
	return requireRow(tag, err)
}

func (r *PGRepository) UpdatePrivacy(ctx context.Context, userID string, p Privacy) error {
	tag, err := r.dbPool.Exec(ctx, `
		UPDATE profiles SET is_visible = $2, show_distance = $3, updated_at = NOW() WHERE user_id = $1
	`, userID, p.IsVisible, p.ShowDistance)
	return requireRow(tag, err)
}

func (r *PGRepository) SetLocation(ctx context.Context, userID string, lat, lng *float64) error {
	tag, err := r.dbPool.Exec(ctx, `
		UPDATE profiles
		SET latitude = $2::float8, longitude = $3::float8,
		    location_updated_at = CASE WHEN $2::float8 IS NULL THEN NULL ELSE NOW() END,
		    updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lng)
	return requireRow(tag, err)
}

// CanView: the target has a profile, no block exists in either direction, and
// the target is visible or already matched with the viewer.
func (r *PGRepository) CanView(ctx context.Context, viewerID, targetID string) (bool, error) {
	var ok bool
	err := r.dbPool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $2
			  AND NOT EXISTS (
				SELECT 1 FROM blocks b
				WHERE (b.blocker_id = $1 AND b.blocked_id = $2) OR (b.blocker_id = $2 AND b.blocked_id = $1)
			  )
			  AND (
				p.is_visible OR $1 = $2 OR EXISTS (
					SELECT 1 FROM matches m
					WHERE m.user_low = LEAST($1::uuid, $2::uuid) AND m.user_high = GREATEST($1::uuid, $2::uuid)
				)
			  )
		)
	`, viewerID, targetID).Scan(&ok)
	return ok, err
}

func requireRow(tag pgconn.CommandTag, err error) error {
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}
