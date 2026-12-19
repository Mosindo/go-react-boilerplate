package profiles

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("profile not found")

type cardRow struct {
	UserID         string
	FirstName      string
	Age            int
	Gender         string
	Bio            string
	JobTitle       string
	City           string
	DistanceKm     *int
	RecentlyActive bool
	IsDemo         bool
}

type interestRow struct {
	UserID string
	CardInterest
}

type Repository interface {
	Ensure(ctx context.Context, userID string) error
	GetOwn(ctx context.Context, userID string) (storedProfile, error)
	ListPhotos(ctx context.Context, userIDs []string) ([]storedPhoto, error)
	ListOwnInterests(ctx context.Context, userID string) ([]Interest, error)
	Catalog(ctx context.Context) ([]Interest, error)
	ApplyPatch(ctx context.Context, userID string, patch ProfilePatch) error
	SetLocation(ctx context.Context, userID string, lat, lng float64, city *string) error
	ClearLocation(ctx context.Context, userID string) error
	UpdatePreferences(ctx context.Context, userID string, p Preferences) error
	UpdateSettings(ctx context.Context, userID string, s Settings) error
	CanView(ctx context.Context, viewerID, targetID string) (bool, error)
	LoadCards(ctx context.Context, viewerID string, userIDs []string) ([]cardRow, []interestRow, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) Ensure(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		WITH p AS (INSERT INTO profiles (user_id) VALUES ($1) ON CONFLICT DO NOTHING)
		INSERT INTO preferences (user_id) VALUES ($1) ON CONFLICT DO NOTHING
	`, userID)
	return err
}

func (r *PGRepository) GetOwn(ctx context.Context, userID string) (storedProfile, error) {
	var p storedProfile
	err := r.db.QueryRow(ctx, `
		SELECT p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city,
		       p.latitude IS NOT NULL, p.discoverable, p.show_distance,
		       pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km
		FROM profiles p
		JOIN preferences pr ON pr.user_id = p.user_id
		WHERE p.user_id = $1
	`, userID).Scan(&p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.JobTitle, &p.City,
		&p.HasLocation, &p.Discoverable, &p.ShowDistance,
		&p.Preferences.InterestedIn, &p.Preferences.AgeMin, &p.Preferences.AgeMax, &p.Preferences.MaxDistanceKm)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

func (r *PGRepository) ListPhotos(ctx context.Context, userIDs []string) ([]storedPhoto, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, position, width, height
		FROM photos WHERE user_id = ANY($1::uuid[])
		ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (storedPhoto, error) {
		var p storedPhoto
		err := row.Scan(&p.ID, &p.UserID, &p.Position, &p.Width, &p.Height)
		return p, err
	})
}

func (r *PGRepository) ListOwnInterests(ctx context.Context, userID string) ([]Interest, error) {
	rows, err := r.db.Query(ctx, `
		SELECT i.id, i.slug, i.label FROM user_interests ui
		JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = $1 ORDER BY i.label
	`, userID)
	if err != nil {
		return nil, err
	}
	return collectInterests(rows)
}

func (r *PGRepository) Catalog(ctx context.Context) ([]Interest, error) {
	rows, err := r.db.Query(ctx, `SELECT id, slug, label FROM interests ORDER BY label`)
	if err != nil {
		return nil, err
	}
	return collectInterests(rows)
}

func collectInterests(rows pgx.Rows) ([]Interest, error) {
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Interest, error) {
		var i Interest
		err := row.Scan(&i.ID, &i.Slug, &i.Label)
		return i, err
	})
}

func (r *PGRepository) ApplyPatch(ctx context.Context, userID string, p ProfilePatch) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var birthdate *time.Time
	if p.Birthdate != nil {
		birthdate = p.Birthdate
	}
	if _, err := tx.Exec(ctx, `
		UPDATE profiles SET
			first_name = COALESCE($2, first_name),
			birthdate  = COALESCE($3, birthdate),
			gender     = COALESCE($4, gender),
			bio        = COALESCE($5, bio),
			job_title  = COALESCE($6, job_title),
			city       = COALESCE($7, city),
			updated_at = NOW()
		WHERE user_id = $1
	`, userID, p.FirstName, birthdate, p.Gender, p.Bio, p.JobTitle, p.City); err != nil {
		return err
	}

	if p.InterestIDs != nil {
		ids := *p.InterestIDs
		if len(ids) > 0 {
			var known int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM interests WHERE id = ANY($1)`, ids).Scan(&known); err != nil {
				return err
			}
			if known != len(ids) {
				return ErrUnknownInterest
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
			return err
		}
		if len(ids) > 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO user_interests (user_id, interest_id)
				SELECT $1, unnest($2::smallint[])
			`, userID, ids); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) SetLocation(ctx context.Context, userID string, lat, lng float64, city *string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE profiles
		SET latitude = $2, longitude = $3, city = COALESCE($4, city), location_updated_at = NOW(), updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lng, city)
	return err
}

func (r *PGRepository) ClearLocation(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE profiles SET latitude = NULL, longitude = NULL, location_updated_at = NULL, updated_at = NOW()
		WHERE user_id = $1
	`, userID)
	return err
}

func (r *PGRepository) UpdatePreferences(ctx context.Context, userID string, p Preferences) error {
	_, err := r.db.Exec(ctx, `
		UPDATE preferences
		SET interested_in = $2, age_min = $3, age_max = $4, max_distance_km = $5, updated_at = NOW()
		WHERE user_id = $1
	`, userID, p.InterestedIn, p.AgeMin, p.AgeMax, p.MaxDistanceKm)
	return err
}

func (r *PGRepository) UpdateSettings(ctx context.Context, userID string, s Settings) error {
	_, err := r.db.Exec(ctx, `
		UPDATE profiles SET discoverable = $2, show_distance = $3, updated_at = NOW() WHERE user_id = $1
	`, userID, s.Discoverable, s.ShowDistance)
	return err
}

// CanView: no block in either direction, the target profile is complete, and
// the target is either discoverable or currently matched with the viewer.
func (r *PGRepository) CanView(ctx context.Context, viewerID, targetID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $2
			  AND p.first_name <> '' AND p.birthdate IS NOT NULL AND p.gender IS NOT NULL
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
			  AND NOT EXISTS (
				SELECT 1 FROM blocks b
				WHERE (b.blocker_id = $1 AND b.blocked_id = $2) OR (b.blocker_id = $2 AND b.blocked_id = $1)
			  )
			  AND (
				p.discoverable
				OR EXISTS (
					SELECT 1 FROM matches m
					WHERE m.ended_at IS NULL
					  AND m.user_a_id = LEAST($1::uuid, $2::uuid) AND m.user_b_id = GREATEST($1::uuid, $2::uuid)
				)
			  )
		)
	`, viewerID, targetID).Scan(&ok)
	return ok, err
}

func (r *PGRepository) LoadCards(ctx context.Context, viewerID string, userIDs []string) ([]cardRow, []interestRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT p.user_id, p.first_name, date_part('year', age(p.birthdate))::int, COALESCE(p.gender, ''),
		       p.bio, p.job_title, p.city,
		       CASE WHEN p.show_distance AND v.latitude IS NOT NULL AND p.latitude IS NOT NULL
		            THEN GREATEST(1, round(distance_km(v.latitude, v.longitude, p.latitude, p.longitude)))::int
		       END,
		       u.last_active_at > NOW() - INTERVAL '1 day',
		       u.is_demo
		FROM profiles p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN profiles v ON v.user_id = $1
		WHERE p.user_id = ANY($2::uuid[]) AND p.birthdate IS NOT NULL
	`, viewerID, userIDs)
	if err != nil {
		return nil, nil, err
	}
	cards, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (cardRow, error) {
		var c cardRow
		err := row.Scan(&c.UserID, &c.FirstName, &c.Age, &c.Gender, &c.Bio, &c.JobTitle, &c.City, &c.DistanceKm, &c.RecentlyActive, &c.IsDemo)
		return c, err
	})
	if err != nil {
		return nil, nil, err
	}

	rows, err = r.db.Query(ctx, `
		SELECT ui.user_id, i.id, i.slug, i.label,
		       EXISTS (SELECT 1 FROM user_interests mine WHERE mine.user_id = $1 AND mine.interest_id = i.id)
		FROM user_interests ui
		JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = ANY($2::uuid[])
		ORDER BY ui.user_id, i.label
	`, viewerID, userIDs)
	if err != nil {
		return nil, nil, err
	}
	interests, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (interestRow, error) {
		var i interestRow
		err := row.Scan(&i.UserID, &i.ID, &i.Slug, &i.Label, &i.Shared)
		return i, err
	})
	return cards, interests, err
}
