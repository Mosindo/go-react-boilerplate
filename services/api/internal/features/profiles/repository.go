package profiles

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("profile not found")

type storedPhoto struct {
	ID       string
	UserID   string
	Position int
}

type Repository interface {
	Get(ctx context.Context, userID string) (Profile, error)
	Upsert(ctx context.Context, userID string, in Input) error
	SetLocation(ctx context.Context, userID string, lat, lon *float64) error
	SetVisibility(ctx context.Context, userID string, visible bool) error
	ListInterests(ctx context.Context) ([]Interest, error)
	CountKnownInterests(ctx context.Context, slugs []string) (int, error)
	LoadBase(ctx context.Context, userIDs []string) ([]Profile, error)
	LoadInterests(ctx context.Context, userIDs []string) (map[string][]Interest, error)
	LoadPhotos(ctx context.Context, userIDs []string) ([]storedPhoto, error)
	CanView(ctx context.Context, viewerID, targetID string, includeDemo bool) (bool, error)
	TouchActivity(ctx context.Context, userID string) error
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

const profileColumns = `
	p.user_id, p.first_name, p.birth_date, p.gender, p.bio, p.job_title, p.city, p.looking_for,
	p.latitude, p.longitude, p.interested_in, p.age_min, p.age_max, p.max_distance_km,
	p.is_visible, u.is_demo`

func scanProfile(row pgx.Row) (Profile, error) {
	var p Profile
	var ageMin, ageMax, distance int16
	err := row.Scan(
		&p.UserID, &p.FirstName, &p.BirthDate, &p.Gender, &p.Bio, &p.JobTitle, &p.City, &p.LookingFor,
		&p.Latitude, &p.Longitude, &p.InterestedIn, &ageMin, &ageMax, &distance,
		&p.IsVisible, &p.IsDemo,
	)
	p.AgeMin, p.AgeMax, p.MaxDistanceKm = int(ageMin), int(ageMax), int(distance)
	return p, err
}

func (r *PGRepository) Get(ctx context.Context, userID string) (Profile, error) {
	p, err := scanProfile(r.dbPool.QueryRow(ctx, `
		SELECT `+profileColumns+`
		FROM profiles p JOIN users u ON u.id = p.user_id
		WHERE p.user_id = $1
	`, userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Profile{}, ErrNotFound
		}
		return Profile{}, err
	}
	return p, nil
}

func (r *PGRepository) Upsert(ctx context.Context, userID string, in Input) error {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (
			user_id, first_name, birth_date, gender, bio, job_title, city, looking_for,
			interested_in, age_min, age_max, max_distance_km
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (user_id) DO UPDATE SET
			first_name = EXCLUDED.first_name,
			birth_date = EXCLUDED.birth_date,
			gender = EXCLUDED.gender,
			bio = EXCLUDED.bio,
			job_title = EXCLUDED.job_title,
			city = EXCLUDED.city,
			looking_for = EXCLUDED.looking_for,
			interested_in = EXCLUDED.interested_in,
			age_min = EXCLUDED.age_min,
			age_max = EXCLUDED.age_max,
			max_distance_km = EXCLUDED.max_distance_km,
			updated_at = NOW()
	`, userID, in.FirstName, in.BirthDate, in.Gender, in.Bio, in.JobTitle, in.City, in.LookingFor,
		in.InterestedIn, in.AgeMin, in.AgeMax, in.MaxDistanceKm); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if len(in.Interests) > 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_slug)
			SELECT $1, unnest($2::text[])
		`, userID, in.Interests); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) SetLocation(ctx context.Context, userID string, lat, lon *float64) error {
	tag, err := r.dbPool.Exec(ctx, `
		UPDATE profiles
		SET latitude = $2, longitude = $3,
		    location_updated_at = CASE WHEN $2::double precision IS NULL THEN NULL ELSE NOW() END,
		    updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lon)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PGRepository) SetVisibility(ctx context.Context, userID string, visible bool) error {
	tag, err := r.dbPool.Exec(ctx, `UPDATE profiles SET is_visible = $2, updated_at = NOW() WHERE user_id = $1`, userID, visible)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.dbPool.Query(ctx, `SELECT slug, label, category FROM interests ORDER BY position, slug`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Interest, error) {
		var i Interest
		err := row.Scan(&i.Slug, &i.Label, &i.Category)
		return i, err
	})
}

func (r *PGRepository) CountKnownInterests(ctx context.Context, slugs []string) (int, error) {
	var n int
	err := r.dbPool.QueryRow(ctx, `SELECT COUNT(*) FROM interests WHERE slug = ANY($1)`, slugs).Scan(&n)
	return n, err
}

func (r *PGRepository) LoadBase(ctx context.Context, userIDs []string) ([]Profile, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT `+profileColumns+`
		FROM profiles p JOIN users u ON u.id = p.user_id
		WHERE p.user_id = ANY($1::uuid[])
	`, userIDs)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Profile, error) {
		return scanProfile(row)
	})
}

func (r *PGRepository) LoadInterests(ctx context.Context, userIDs []string) (map[string][]Interest, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT ui.user_id, i.slug, i.label, i.category
		FROM user_interests ui
		JOIN interests i ON i.slug = ui.interest_slug
		WHERE ui.user_id = ANY($1::uuid[])
		ORDER BY i.position, i.slug
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[string][]Interest, len(userIDs))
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

func (r *PGRepository) LoadPhotos(ctx context.Context, userIDs []string) ([]storedPhoto, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT id, user_id, position
		FROM photos
		WHERE user_id = ANY($1::uuid[])
		ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (storedPhoto, error) {
		var p storedPhoto
		var pos int16
		err := row.Scan(&p.ID, &p.UserID, &pos)
		p.Position = int(pos)
		return p, err
	})
}

// CanView: a member may see a profile when neither side blocked the other and
// either they are matched, or the target is a complete, visible profile.
func (r *PGRepository) CanView(ctx context.Context, viewerID, targetID string, includeDemo bool) (bool, error) {
	var ok bool
	err := r.dbPool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM profiles p
			JOIN users u ON u.id = p.user_id
			WHERE p.user_id = $2
			  AND NOT EXISTS (
				SELECT 1 FROM blocks b
				WHERE (b.blocker_id = $1 AND b.blocked_id = $2)
				   OR (b.blocker_id = $2 AND b.blocked_id = $1)
			  )
			  AND (
				EXISTS (
					SELECT 1 FROM matches m
					WHERE m.user_a_id = LEAST($1::uuid, $2::uuid) AND m.user_b_id = GREATEST($1::uuid, $2::uuid)
				)
				OR (
					p.is_visible
					AND ($3 OR NOT u.is_demo)
					AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
				)
			  )
		)
	`, viewerID, targetID, includeDemo).Scan(&ok)
	return ok, err
}

func (r *PGRepository) TouchActivity(ctx context.Context, userID string) error {
	_, err := r.dbPool.Exec(ctx, `
		UPDATE profiles SET last_active_at = NOW()
		WHERE user_id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}
