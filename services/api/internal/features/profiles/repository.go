package profiles

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errRepoNotFound        = errors.New("not found")
	errRepoUnknownInterest = errors.New("unknown interest")
)

type Repository interface {
	GetProfile(ctx context.Context, userID string) (*Profile, error)
	GetPreferences(ctx context.Context, userID string) (Preferences, error)
	GetUserInterests(ctx context.Context, userID string) ([]Interest, error)
	GetPhotos(ctx context.Context, userID string) ([]Photo, error)
	UpsertProfile(ctx context.Context, p Profile, interestIDs []int) error
	UpdatePreferences(ctx context.Context, userID string, prefs Preferences) error
	UpdateLocation(ctx context.Context, userID string, lat, lng float64, city *string) error
	ListInterests(ctx context.Context) ([]Interest, error)
	CanView(ctx context.Context, viewerID, targetID string) (bool, error)
	LoadPublicProfiles(ctx context.Context, viewerID string, userIDs []string) (map[string]*PublicProfile, error)
}

type PGRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) *PGRepository {
	return &PGRepository{pool: pool}
}

func (r *PGRepository) GetProfile(ctx context.Context, userID string) (*Profile, error) {
	var p Profile
	err := r.pool.QueryRow(ctx, `
		SELECT user_id, first_name, birthdate, gender, bio, job_title, height_cm, city, latitude IS NOT NULL, updated_at
		FROM profiles WHERE user_id = $1
	`, userID).Scan(&p.UserID, &p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.JobTitle, &p.HeightCm, &p.City, &p.HasLocation, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PGRepository) GetPreferences(ctx context.Context, userID string) (Preferences, error) {
	var p Preferences
	err := r.pool.QueryRow(ctx, `
		SELECT interested_in, min_age, max_age, max_distance_km, discoverable, show_distance, read_receipts
		FROM preferences WHERE user_id = $1
	`, userID).Scan(&p.InterestedIn, &p.MinAge, &p.MaxAge, &p.MaxDistanceKm, &p.Discoverable, &p.ShowDistance, &p.ReadReceipts)
	if errors.Is(err, pgx.ErrNoRows) {
		return Preferences{}, errRepoNotFound
	}
	return p, err
}

func (r *PGRepository) GetUserInterests(ctx context.Context, userID string) ([]Interest, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT i.id, i.slug, i.label
		FROM user_interests ui JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = $1
		ORDER BY i.label
	`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Interest, error) {
		var i Interest
		err := row.Scan(&i.ID, &i.Slug, &i.Label)
		return i, err
	})
}

func (r *PGRepository) GetPhotos(ctx context.Context, userID string) ([]Photo, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, storage_key, position, width, height FROM photos WHERE user_id = $1 ORDER BY position
	`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanPhoto)
}

func scanPhoto(row pgx.CollectableRow) (Photo, error) {
	var p Photo
	err := row.Scan(&p.ID, &p.StorageKey, &p.Position, &p.Width, &p.Height)
	return p, err
}

func (r *PGRepository) UpsertProfile(ctx context.Context, p Profile, interestIDs []int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, height_cm, city)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (user_id) DO UPDATE SET
			first_name = EXCLUDED.first_name,
			birthdate = EXCLUDED.birthdate,
			gender = EXCLUDED.gender,
			bio = EXCLUDED.bio,
			job_title = EXCLUDED.job_title,
			height_cm = EXCLUDED.height_cm,
			city = EXCLUDED.city,
			updated_at = NOW()
	`, p.UserID, p.FirstName, p.Birthdate, p.Gender, p.Bio, p.JobTitle, p.HeightCm, p.City)
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, p.UserID); err != nil {
		return err
	}
	if len(interestIDs) > 0 {
		ids := make([]int16, len(interestIDs))
		for i, id := range interestIDs {
			ids[i] = int16(id)
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id)
			SELECT $1, unnest($2::smallint[])
		`, p.UserID, ids)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				return errRepoUnknownInterest
			}
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) UpdatePreferences(ctx context.Context, userID string, p Preferences) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, min_age, max_age, max_distance_km, discoverable, show_distance, read_receipts)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (user_id) DO UPDATE SET
			interested_in = EXCLUDED.interested_in,
			min_age = EXCLUDED.min_age,
			max_age = EXCLUDED.max_age,
			max_distance_km = EXCLUDED.max_distance_km,
			discoverable = EXCLUDED.discoverable,
			show_distance = EXCLUDED.show_distance,
			read_receipts = EXCLUDED.read_receipts,
			updated_at = NOW()
	`, userID, p.InterestedIn, p.MinAge, p.MaxAge, p.MaxDistanceKm, p.Discoverable, p.ShowDistance, p.ReadReceipts)
	return err
}

func (r *PGRepository) UpdateLocation(ctx context.Context, userID string, lat, lng float64, city *string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE profiles
		SET latitude = $2, longitude = $3, city = COALESCE($4, city), location_updated_at = NOW(), updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lng, city)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errRepoNotFound
	}
	return nil
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, slug, label FROM interests ORDER BY label`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Interest, error) {
		var i Interest
		err := row.Scan(&i.ID, &i.Slug, &i.Label)
		return i, err
	})
}

// CanView: nobody sees a profile across a block; otherwise a profile is visible when it is
// discoverable or when both members are matched.
func (r *PGRepository) CanView(ctx context.Context, viewerID, targetID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM profiles p
			JOIN preferences pr ON pr.user_id = p.user_id
			WHERE p.user_id = $2
			  AND NOT EXISTS (
				SELECT 1 FROM blocks b
				WHERE (b.blocker_id = $1 AND b.blocked_id = $2) OR (b.blocker_id = $2 AND b.blocked_id = $1)
			  )
			  AND (
				$1 = $2
				OR pr.discoverable
				OR EXISTS (
					SELECT 1 FROM matches m
					WHERE m.user_a_id = LEAST($1::uuid, $2::uuid) AND m.user_b_id = GREATEST($1::uuid, $2::uuid)
				)
			  )
		)
	`, viewerID, targetID).Scan(&ok)
	return ok, err
}

// LoadPublicProfiles fetches cards for many users in three queries (no N+1). Distance is
// computed relative to the viewer and omitted when the member hides it.
func (r *PGRepository) LoadPublicProfiles(ctx context.Context, viewerID string, userIDs []string) (map[string]*PublicProfile, error) {
	result := make(map[string]*PublicProfile, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.height_cm, p.city, u.is_demo, u.last_active_at,
		       CASE WHEN pr.show_distance AND v.latitude IS NOT NULL AND p.latitude IS NOT NULL
		            THEN distance_km(v.latitude, v.longitude, p.latitude, p.longitude) END
		FROM profiles p
		JOIN users u ON u.id = p.user_id
		JOIN preferences pr ON pr.user_id = p.user_id
		LEFT JOIN profiles v ON v.user_id = $1
		WHERE p.user_id = ANY($2::uuid[])
	`, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var p PublicProfile
		if err := rows.Scan(&p.UserID, &p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.JobTitle, &p.HeightCm, &p.City, &p.IsDemo, &p.LastActive, &p.DistanceKm); err != nil {
			rows.Close()
			return nil, err
		}
		p.Photos = []Photo{}
		p.Interests = []Interest{}
		result[p.UserID] = &p
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	photoRows, err := r.pool.Query(ctx, `
		SELECT user_id, id, storage_key, position, width, height
		FROM photos WHERE user_id = ANY($1::uuid[])
		ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	for photoRows.Next() {
		var userID string
		var ph Photo
		if err := photoRows.Scan(&userID, &ph.ID, &ph.StorageKey, &ph.Position, &ph.Width, &ph.Height); err != nil {
			photoRows.Close()
			return nil, err
		}
		if p, ok := result[userID]; ok {
			p.Photos = append(p.Photos, ph)
		}
	}
	photoRows.Close()
	if err := photoRows.Err(); err != nil {
		return nil, err
	}

	interestRows, err := r.pool.Query(ctx, `
		SELECT ui.user_id, i.id, i.slug, i.label
		FROM user_interests ui JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = ANY($1::uuid[])
		ORDER BY i.label
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer interestRows.Close()
	for interestRows.Next() {
		var userID string
		var in Interest
		if err := interestRows.Scan(&userID, &in.ID, &in.Slug, &in.Label); err != nil {
			return nil, err
		}
		if p, ok := result[userID]; ok {
			p.Interests = append(p.Interests, in)
		}
	}
	return result, interestRows.Err()
}
