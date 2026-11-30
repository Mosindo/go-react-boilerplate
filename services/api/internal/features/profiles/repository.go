package profiles

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errRepoNotFound = errors.New("profile not found")

// DistanceSQL returns a haversine expression (in km) between two coordinate
// pairs given as SQL expressions.
func DistanceSQL(lat1, lng1, lat2, lng2 string) string {
	return `(6371 * 2 * asin(sqrt(
		power(sin(radians(` + lat2 + ` - ` + lat1 + `) / 2), 2) +
		cos(radians(` + lat1 + `)) * cos(radians(` + lat2 + `)) *
		power(sin(radians(` + lng2 + ` - ` + lng1 + `) / 2), 2)
	)))`
}

// BlockedEitherWaySQL is a predicate that is true when two users blocked
// each other in any direction.
func BlockedEitherWaySQL(a, b string) string {
	return `EXISTS (SELECT 1 FROM blocks bl WHERE (bl.blocker_id = ` + a + ` AND bl.blocked_id = ` + b + `)
	   OR (bl.blocker_id = ` + b + ` AND bl.blocked_id = ` + a + `))`
}

type PhotoRow struct {
	ID         string
	UserID     string
	StorageKey string
	Position   int
	Width      int
	Height     int
}

type mineRow struct {
	MyProfile
	birth time.Time
}

type publicRow struct {
	UserID    string
	FirstName string
	Birthdate time.Time
	Gender    string
	Bio       string
	JobTitle  string
	City      string
	Distance  *float64
	ShowDist  bool
	IsDemo    bool
}

type Repository interface {
	GetMine(ctx context.Context, userID string) (mineRow, error)
	Upsert(ctx context.Context, userID string, v validatedProfile) error
	SetLocation(ctx context.Context, userID string, lat, lng float64, city *string) error
	ClearLocation(ctx context.Context, userID string) error
	ListInterests(ctx context.Context) ([]Interest, error)
	CountInterests(ctx context.Context, ids []int) (int, error)
	InterestsFor(ctx context.Context, userIDs []string) (map[string][]Interest, error)
	PhotosFor(ctx context.Context, userIDs []string) (map[string][]PhotoRow, error)
	PublicRows(ctx context.Context, viewerID string, userIDs []string) (map[string]publicRow, error)
	CanView(ctx context.Context, viewerID, targetID string) (bool, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) GetMine(ctx context.Context, userID string) (mineRow, error) {
	var m mineRow
	err := r.db.QueryRow(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city,
		       p.latitude IS NOT NULL, p.location_updated_at, p.discoverable, p.show_distance,
		       pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km
		FROM profiles p
		JOIN preferences pr ON pr.user_id = p.user_id
		WHERE p.user_id = $1
	`, userID).Scan(
		&m.UserID, &m.FirstName, &m.birth, &m.Gender, &m.Bio, &m.JobTitle, &m.City,
		&m.HasLocation, &m.LocationUpdatedAt, &m.Settings.Discoverable, &m.Settings.ShowDistance,
		&m.Preferences.InterestedIn, &m.Preferences.AgeMin, &m.Preferences.AgeMax, &m.Preferences.MaxDistanceKm,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return mineRow{}, errRepoNotFound
	}
	return m, err
}

func (r *PGRepository) Upsert(ctx context.Context, userID string, v validatedProfile) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, city, discoverable, show_distance)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (user_id) DO UPDATE SET
			first_name = EXCLUDED.first_name,
			birthdate = EXCLUDED.birthdate,
			gender = EXCLUDED.gender,
			bio = EXCLUDED.bio,
			job_title = EXCLUDED.job_title,
			city = EXCLUDED.city,
			discoverable = EXCLUDED.discoverable,
			show_distance = EXCLUDED.show_distance,
			updated_at = NOW()
	`, userID, v.FirstName, v.Birthdate, v.Gender, v.Bio, v.JobTitle, v.City, v.Settings.Discoverable, v.Settings.ShowDistance); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, age_min, age_max, max_distance_km)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE SET
			interested_in = EXCLUDED.interested_in,
			age_min = EXCLUDED.age_min,
			age_max = EXCLUDED.age_max,
			max_distance_km = EXCLUDED.max_distance_km,
			updated_at = NOW()
	`, userID, v.Preferences.InterestedIn, v.Preferences.AgeMin, v.Preferences.AgeMax, v.Preferences.MaxDistanceKm); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if len(v.InterestIDs) > 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id)
			SELECT $1, unnest($2::smallint[])
		`, userID, v.InterestIDs); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) SetLocation(ctx context.Context, userID string, lat, lng float64, city *string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE profiles
		SET latitude = $2, longitude = $3, city = COALESCE($4, city),
		    location_updated_at = NOW(), updated_at = NOW()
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

func (r *PGRepository) ClearLocation(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE profiles SET latitude = NULL, longitude = NULL, location_updated_at = NULL, updated_at = NOW()
		WHERE user_id = $1
	`, userID)
	return err
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.db.Query(ctx, `SELECT id, slug, label, category FROM interests ORDER BY category, label`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Interest, error) {
		var i Interest
		err := row.Scan(&i.ID, &i.Slug, &i.Label, &i.Category)
		return i, err
	})
}

func (r *PGRepository) CountInterests(ctx context.Context, ids []int) (int, error) {
	var n int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM interests WHERE id = ANY($1::smallint[])`, ids).Scan(&n)
	return n, err
}

func (r *PGRepository) InterestsFor(ctx context.Context, userIDs []string) (map[string][]Interest, error) {
	rows, err := r.db.Query(ctx, `
		SELECT ui.user_id, i.id, i.slug, i.label, i.category
		FROM user_interests ui
		JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = ANY($1::uuid[])
		ORDER BY i.label
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string][]Interest, len(userIDs))
	for rows.Next() {
		var uid string
		var i Interest
		if err := rows.Scan(&uid, &i.ID, &i.Slug, &i.Label, &i.Category); err != nil {
			return nil, err
		}
		out[uid] = append(out[uid], i)
	}
	return out, rows.Err()
}

func (r *PGRepository) PhotosFor(ctx context.Context, userIDs []string) (map[string][]PhotoRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, storage_key, position, width, height
		FROM photos
		WHERE user_id = ANY($1::uuid[])
		ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string][]PhotoRow, len(userIDs))
	for rows.Next() {
		var p PhotoRow
		if err := rows.Scan(&p.ID, &p.UserID, &p.StorageKey, &p.Position, &p.Width, &p.Height); err != nil {
			return nil, err
		}
		out[p.UserID] = append(out[p.UserID], p)
	}
	return out, rows.Err()
}

func (r *PGRepository) PublicRows(ctx context.Context, viewerID string, userIDs []string) (map[string]publicRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city,
		       CASE WHEN me.latitude IS NOT NULL AND p.latitude IS NOT NULL
		            THEN `+DistanceSQL("me.latitude", "me.longitude", "p.latitude", "p.longitude")+`
		       END,
		       p.show_distance, u.is_demo
		FROM profiles p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN profiles me ON me.user_id = $1
		WHERE p.user_id = ANY($2::uuid[])
	`, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]publicRow, len(userIDs))
	for rows.Next() {
		var p publicRow
		if err := rows.Scan(&p.UserID, &p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.JobTitle, &p.City, &p.Distance, &p.ShowDist, &p.IsDemo); err != nil {
			return nil, err
		}
		out[p.UserID] = p
	}
	return out, rows.Err()
}

// CanView: a member may open another profile when neither blocked the other
// and the target is discoverable, matched with the viewer, or liked the viewer.
func (r *PGRepository) CanView(ctx context.Context, viewerID, targetID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $2
			  AND NOT `+BlockedEitherWaySQL("$1::uuid", "$2::uuid")+`
			  AND (
			    p.discoverable
			    OR EXISTS (SELECT 1 FROM matches m WHERE m.user_a_id = LEAST($1::uuid, $2::uuid) AND m.user_b_id = GREATEST($1::uuid, $2::uuid))
			    OR EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = $2 AND s.target_id = $1 AND s.action = 'like')
			  )
		)
	`, viewerID, targetID).Scan(&ok)
	return ok, err
}
