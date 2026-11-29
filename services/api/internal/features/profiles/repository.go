package profiles

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProfileNotFound = errors.New("profile not found")
	ErrUnknownInterest = errors.New("unknown interest")
)

// CardRow is the raw data needed to render a Card.
type CardRow struct {
	UserID           string
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	JobTitle         string
	Education        string
	City             string
	HeightCm         *int
	RelationshipGoal *string
	DistanceKm       *float64
	IsDemo           bool
}

type UserInterest struct {
	UserID   string
	Interest Interest
}

type Repository interface {
	ListInterests(ctx context.Context) ([]Interest, error)
	GetProfile(ctx context.Context, userID string) (Profile, error)
	UpsertProfile(ctx context.Context, userID string, in ProfileInput) error
	GetPreferences(ctx context.Context, userID string) (Preferences, error)
	UpsertPreferences(ctx context.Context, userID string, prefs Preferences) error
	SetLocation(ctx context.Context, userID string, lat, lon *float64) error
	SetPrivacy(ctx context.Context, userID string, discoverable, showDistance *bool) error
	Touch(ctx context.Context, userID string) error
	CardRows(ctx context.Context, viewerID string, userIDs []string) ([]CardRow, error)
	InterestsForUsers(ctx context.Context, userIDs []string) ([]UserInterest, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.dbPool.Query(ctx, `SELECT id, slug, label, category FROM interests ORDER BY category, label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Interest, 0, 64)
	for rows.Next() {
		var i Interest
		if err := rows.Scan(&i.ID, &i.Slug, &i.Label, &i.Category); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

func (r *PGRepository) GetProfile(ctx context.Context, userID string) (Profile, error) {
	var p Profile
	err := r.dbPool.QueryRow(ctx, `
		SELECT user_id, first_name, birthdate, gender, bio, job_title, education, city,
		       height_cm, relationship_goal, latitude IS NOT NULL, location_updated_at,
		       discoverable, show_distance, created_at, updated_at
		FROM profiles WHERE user_id = $1
	`, userID).Scan(&p.UserID, &p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.JobTitle, &p.Education, &p.City,
		&p.HeightCm, &p.RelationshipGoal, &p.HasLocation, &p.LocationUpdatedAt,
		&p.Discoverable, &p.ShowDistance, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, ErrProfileNotFound
	}
	return p, err
}

// UpsertProfile writes the profile and replaces its interests atomically.
func (r *PGRepository) UpsertProfile(ctx context.Context, userID string, in ProfileInput) error {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, education, city, height_cm, relationship_goal)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (user_id) DO UPDATE SET
			first_name = EXCLUDED.first_name,
			birthdate = EXCLUDED.birthdate,
			gender = EXCLUDED.gender,
			bio = EXCLUDED.bio,
			job_title = EXCLUDED.job_title,
			education = EXCLUDED.education,
			city = EXCLUDED.city,
			height_cm = EXCLUDED.height_cm,
			relationship_goal = EXCLUDED.relationship_goal,
			updated_at = NOW()
	`, userID, in.FirstName, in.Birthdate, in.Gender, in.Bio, in.JobTitle, in.Education, in.City, in.HeightCm, in.RelationshipGoal); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if len(in.InterestIDs) > 0 {
		tag, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id)
			SELECT $1, i.id FROM interests i WHERE i.id = ANY($2::smallint[])
		`, userID, in.InterestIDs)
		if err != nil {
			return err
		}
		if int(tag.RowsAffected()) != len(in.InterestIDs) {
			return ErrUnknownInterest
		}
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) GetPreferences(ctx context.Context, userID string) (Preferences, error) {
	var p Preferences
	err := r.dbPool.QueryRow(ctx, `
		SELECT interested_in, age_min, age_max, max_distance_km FROM preferences WHERE user_id = $1
	`, userID).Scan(&p.InterestedIn, &p.AgeMin, &p.AgeMax, &p.MaxDistanceKm)
	if errors.Is(err, pgx.ErrNoRows) {
		return Preferences{}, ErrProfileNotFound
	}
	return p, err
}

func (r *PGRepository) UpsertPreferences(ctx context.Context, userID string, p Preferences) error {
	_, err := r.dbPool.Exec(ctx, `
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
		return ErrProfileNotFound
	}
	return nil
}

func (r *PGRepository) SetPrivacy(ctx context.Context, userID string, discoverable, showDistance *bool) error {
	tag, err := r.dbPool.Exec(ctx, `
		UPDATE profiles
		SET discoverable = COALESCE($2, discoverable),
		    show_distance = COALESCE($3, show_distance),
		    updated_at = NOW()
		WHERE user_id = $1
	`, userID, discoverable, showDistance)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}

// Touch records activity at most every five minutes to avoid write churn.
func (r *PGRepository) Touch(ctx context.Context, userID string) error {
	_, err := r.dbPool.Exec(ctx, `
		UPDATE profiles SET last_active_at = NOW()
		WHERE user_id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}

// CardRows loads public profile data for a batch of users. Distance is only
// computed when both parties have a location and the target shares distance.
func (r *PGRepository) CardRows(ctx context.Context, viewerID string, userIDs []string) ([]CardRow, error) {
	if len(userIDs) == 0 {
		return []CardRow{}, nil
	}
	rows, err := r.dbPool.Query(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.education, p.city,
		       p.height_cm, p.relationship_goal,
		       CASE WHEN p.show_distance AND v.latitude IS NOT NULL AND p.latitude IS NOT NULL
		            THEN distance_km(v.latitude, v.longitude, p.latitude, p.longitude)
		       END,
		       u.is_demo
		FROM profiles p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN profiles v ON v.user_id = $1
		WHERE p.user_id = ANY($2::uuid[])
	`, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]CardRow, 0, len(userIDs))
	for rows.Next() {
		var c CardRow
		if err := rows.Scan(&c.UserID, &c.FirstName, &c.Birthdate, &c.Gender, &c.Bio, &c.JobTitle, &c.Education, &c.City,
			&c.HeightCm, &c.RelationshipGoal, &c.DistanceKm, &c.IsDemo); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (r *PGRepository) InterestsForUsers(ctx context.Context, userIDs []string) ([]UserInterest, error) {
	if len(userIDs) == 0 {
		return []UserInterest{}, nil
	}
	rows, err := r.dbPool.Query(ctx, `
		SELECT ui.user_id, i.id, i.slug, i.label, i.category
		FROM user_interests ui
		JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = ANY($1::uuid[])
		ORDER BY ui.user_id, i.label
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]UserInterest, 0)
	for rows.Next() {
		var ui UserInterest
		if err := rows.Scan(&ui.UserID, &ui.Interest.ID, &ui.Interest.Slug, &ui.Interest.Label, &ui.Interest.Category); err != nil {
			return nil, err
		}
		items = append(items, ui)
	}
	return items, rows.Err()
}

func isCheckViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23514"
}
