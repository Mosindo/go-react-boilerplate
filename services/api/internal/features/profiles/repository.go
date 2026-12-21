package profiles

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/platform/geo"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoNotFound = errors.New("profiles: not found")

type storedProfile struct {
	UserID           string
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	JobTitle         string
	RelationshipGoal string
	City             string
	HasLocation      bool
	IsVisible        bool
	ShowDistance     bool
	IsDemo           bool
	// UnderReview is set when moderation removed the profile from discovery.
	UnderReview bool
}

type storedPublic struct {
	storedProfile
	DistanceKm *float64
	MatchID    *string
}

type storedPhoto struct {
	UserID   string
	ID       string
	Position int
	Width    int
	Height   int
}

type Repository interface {
	ListInterests(ctx context.Context) ([]Interest, error)
	GetOwn(ctx context.Context, userID string) (storedProfile, Preferences, error)
	Upsert(ctx context.Context, userID string, fields ProfileFields, defaults Preferences) error
	UpdatePreferences(ctx context.Context, userID string, prefs Preferences) error
	UpdateLocation(ctx context.Context, userID string, lat, lon float64, city *string) error
	ClearLocation(ctx context.Context, userID string) error
	ReplaceInterests(ctx context.Context, userID string, slugs []string) error
	UpdateSettings(ctx context.Context, userID string, isVisible, showDistance bool) error
	GetPublic(ctx context.Context, viewerID, targetID string) (storedPublic, error)
	PhotosByUser(ctx context.Context, userIDs []string) (map[string][]storedPhoto, error)
	InterestsByUser(ctx context.Context, userIDs []string) (map[string][]Interest, error)
	TouchActive(ctx context.Context, userID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.db.Query(ctx, `SELECT slug, label FROM interests ORDER BY sort_order, label`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Interest, error) {
		var i Interest
		err := row.Scan(&i.Slug, &i.Label)
		return i, err
	})
}

const profileColumns = `p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.relationship_goal,
	p.city, p.latitude IS NOT NULL, p.is_visible, p.show_distance, p.is_demo,
	p.moderation_hidden_at IS NOT NULL`

func scanProfile(row pgx.Row, extra ...any) (storedProfile, error) {
	var p storedProfile
	dest := []any{&p.UserID, &p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.JobTitle, &p.RelationshipGoal,
		&p.City, &p.HasLocation, &p.IsVisible, &p.ShowDistance, &p.IsDemo, &p.UnderReview}
	err := row.Scan(append(dest, extra...)...)
	return p, err
}

func (r *PGRepository) GetOwn(ctx context.Context, userID string) (storedProfile, Preferences, error) {
	var prefs Preferences
	p, err := scanProfile(r.db.QueryRow(ctx, `
		SELECT `+profileColumns+`, pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km
		FROM profiles p
		JOIN preferences pr ON pr.user_id = p.user_id
		WHERE p.user_id = $1
	`, userID), &prefs.InterestedIn, &prefs.AgeMin, &prefs.AgeMax, &prefs.MaxDistanceKm)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return storedProfile{}, Preferences{}, errRepoNotFound
		}
		return storedProfile{}, Preferences{}, err
	}
	return p, prefs, nil
}

func (r *PGRepository) Upsert(ctx context.Context, userID string, f ProfileFields, defaults Preferences) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, relationship_goal, city)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (user_id) DO UPDATE SET
			first_name = EXCLUDED.first_name,
			birthdate = EXCLUDED.birthdate,
			gender = EXCLUDED.gender,
			bio = EXCLUDED.bio,
			job_title = EXCLUDED.job_title,
			relationship_goal = EXCLUDED.relationship_goal,
			city = EXCLUDED.city,
			updated_at = NOW()
	`, userID, f.FirstName, f.Birthdate, f.Gender, f.Bio, f.JobTitle, f.RelationshipGoal, f.City); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, age_min, age_max, max_distance_km)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO NOTHING
	`, userID, defaults.InterestedIn, defaults.AgeMin, defaults.AgeMax, defaults.MaxDistanceKm); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) execRequireRow(ctx context.Context, sql string, args ...any) error {
	tag, err := r.db.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errRepoNotFound
	}
	return nil
}

func (r *PGRepository) UpdatePreferences(ctx context.Context, userID string, p Preferences) error {
	return r.execRequireRow(ctx, `
		UPDATE preferences
		SET interested_in = $2, age_min = $3, age_max = $4, max_distance_km = $5, updated_at = NOW()
		WHERE user_id = $1
	`, userID, p.InterestedIn, p.AgeMin, p.AgeMax, p.MaxDistanceKm)
}

func (r *PGRepository) UpdateLocation(ctx context.Context, userID string, lat, lon float64, city *string) error {
	return r.execRequireRow(ctx, `
		UPDATE profiles
		SET latitude = $2, longitude = $3, city = COALESCE($4, city), location_updated_at = NOW(), updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lon, city)
}

func (r *PGRepository) ClearLocation(ctx context.Context, userID string) error {
	return r.execRequireRow(ctx, `
		UPDATE profiles
		SET latitude = NULL, longitude = NULL, location_updated_at = NOW(), updated_at = NOW()
		WHERE user_id = $1
	`, userID)
}

var errUnknownInterest = errors.New("profiles: unknown interest")

func (r *PGRepository) ReplaceInterests(ctx context.Context, userID string, slugs []string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM profiles WHERE user_id = $1)`, userID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return errRepoNotFound
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO user_interests (user_id, interest_id)
		SELECT $1, id FROM interests WHERE slug = ANY($2)
	`, userID, slugs)
	if err != nil {
		return err
	}
	if int(tag.RowsAffected()) != len(slugs) {
		return errUnknownInterest
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) UpdateSettings(ctx context.Context, userID string, isVisible, showDistance bool) error {
	return r.execRequireRow(ctx, `
		UPDATE profiles SET is_visible = $2, show_distance = $3, updated_at = NOW() WHERE user_id = $1
	`, userID, isVisible, showDistance)
}

// GetPublic loads target as seen by viewer. Blocks in either direction make
// the profile invisible. Visibility rules are applied by the service.
func (r *PGRepository) GetPublic(ctx context.Context, viewerID, targetID string) (storedPublic, error) {
	var out storedPublic
	p, err := scanProfile(r.db.QueryRow(ctx, `
		SELECT `+profileColumns+`,
		       CASE WHEN v.latitude IS NOT NULL AND p.latitude IS NOT NULL
		            THEN `+geo.HaversineSQL("v.latitude", "v.longitude", "p.latitude", "p.longitude")+` END,
		       m.id::text
		FROM profiles p
		JOIN profiles v ON v.user_id = $1
		LEFT JOIN matches m
		       ON m.user_a_id = LEAST($1::uuid, $2::uuid)
		      AND m.user_b_id = GREATEST($1::uuid, $2::uuid)
		      AND m.unmatched_at IS NULL
		WHERE p.user_id = $2
		  AND NOT EXISTS (
		      SELECT 1 FROM blocks b
		      WHERE (b.blocker_id = $1 AND b.blocked_id = $2) OR (b.blocker_id = $2 AND b.blocked_id = $1)
		  )
	`, viewerID, targetID), &out.DistanceKm, &out.MatchID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return storedPublic{}, errRepoNotFound
		}
		return storedPublic{}, err
	}
	out.storedProfile = p
	return out, nil
}

// PhotosByUser batch-loads photos ordered by position (no N+1).
func (r *PGRepository) PhotosByUser(ctx context.Context, userIDs []string) (map[string][]storedPhoto, error) {
	out := make(map[string][]storedPhoto, len(userIDs))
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
		var p storedPhoto
		if err := rows.Scan(&p.UserID, &p.ID, &p.Position, &p.Width, &p.Height); err != nil {
			return nil, err
		}
		out[p.UserID] = append(out[p.UserID], p)
	}
	return out, rows.Err()
}

// InterestsByUser batch-loads interests (no N+1).
func (r *PGRepository) InterestsByUser(ctx context.Context, userIDs []string) (map[string][]Interest, error) {
	out := make(map[string][]Interest, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT ui.user_id, i.slug, i.label
		FROM user_interests ui
		JOIN interests i ON i.id = ui.interest_id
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

// TouchActive refreshes last_active_at at most every 5 minutes.
func (r *PGRepository) TouchActive(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE profiles SET last_active_at = NOW()
		WHERE user_id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}
