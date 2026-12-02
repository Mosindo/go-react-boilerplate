package profiles

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrRepoNotFound = errors.New("profile not found")

type StoredProfile struct {
	UserID         string
	FirstName      string
	Birthdate      time.Time
	Gender         string
	Bio            string
	City           string
	HasLocation    bool
	IsVisible      bool
	ShowDistance   bool
	IsDemo         bool
	LastActiveAt   time.Time
	DistanceKm     *float64
	HasPreferences bool
	Preferences    Preferences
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
	GetOwnProfile(ctx context.Context, userID string) (StoredProfile, error)
	UpsertProfile(ctx context.Context, userID string, in ProfileInput) error
	UpsertPreferences(ctx context.Context, userID string, prefs Preferences) error
	SetLocation(ctx context.Context, userID string, lat, lng *float64) error
	SetPrivacy(ctx context.Context, userID string, isVisible, showDistance *bool) error
	CanView(ctx context.Context, viewerID, targetID string) (bool, error)
	LoadProfiles(ctx context.Context, viewerID string, userIDs []string) ([]StoredProfile, error)
	PhotosByUser(ctx context.Context, userIDs []string) (map[string][]StoredPhoto, error)
	InterestsByUser(ctx context.Context, userIDs []string) (map[string][]Interest, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.db.Query(ctx, `SELECT id, slug, label FROM interests ORDER BY label`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Interest, error) {
		var i Interest
		err := row.Scan(&i.ID, &i.Slug, &i.Label)
		return i, err
	})
}

func (r *PGRepository) GetOwnProfile(ctx context.Context, userID string) (StoredProfile, error) {
	var p StoredProfile
	var interestedIn []string
	var ageMin, ageMax, maxDistance *int
	err := r.db.QueryRow(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.city,
		       p.lat_approx IS NOT NULL, p.is_visible, p.show_distance, u.is_demo, u.last_active_at,
		       pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km
		FROM profiles p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN preferences pr ON pr.user_id = p.user_id
		WHERE p.user_id = $1
	`, userID).Scan(&p.UserID, &p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.City,
		&p.HasLocation, &p.IsVisible, &p.ShowDistance, &p.IsDemo, &p.LastActiveAt,
		&interestedIn, &ageMin, &ageMax, &maxDistance)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredProfile{}, ErrRepoNotFound
	}
	if err != nil {
		return StoredProfile{}, err
	}
	if ageMin != nil {
		p.HasPreferences = true
		p.Preferences = Preferences{InterestedIn: interestedIn, AgeMin: *ageMin, AgeMax: *ageMax, MaxDistanceKm: *maxDistance}
	}
	return p, nil
}

func (r *PGRepository) UpsertProfile(ctx context.Context, userID string, in ProfileInput) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, city)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (user_id) DO UPDATE SET
				first_name = EXCLUDED.first_name,
				birthdate = EXCLUDED.birthdate,
				gender = EXCLUDED.gender,
				bio = EXCLUDED.bio,
				city = EXCLUDED.city,
				updated_at = NOW()
		`, userID, in.FirstName, in.Birthdate, in.Gender, in.Bio, in.City); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
			return err
		}
		if len(in.InterestIDs) == 0 {
			return nil
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id)
			SELECT $1, unnest($2::smallint[])
		`, userID, in.InterestIDs)
		return err
	})
}

func (r *PGRepository) UpsertPreferences(ctx context.Context, userID string, p Preferences) error {
	_, err := r.db.Exec(ctx, `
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

func (r *PGRepository) SetLocation(ctx context.Context, userID string, lat, lng *float64) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE profiles
		SET lat_approx = $2, lng_approx = $3,
		    location_updated_at = CASE WHEN $2::double precision IS NULL THEN NULL ELSE NOW() END,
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

func (r *PGRepository) SetPrivacy(ctx context.Context, userID string, isVisible, showDistance *bool) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE profiles
		SET is_visible = COALESCE($2, is_visible),
		    show_distance = COALESCE($3, show_distance),
		    updated_at = NOW()
		WHERE user_id = $1
	`, userID, isVisible, showDistance)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRepoNotFound
	}
	return nil
}

// CanView reports whether viewer may open target's profile: nobody blocked anybody and the
// target is either visible in discovery or already matched with the viewer.
func (r *PGRepository) CanView(ctx context.Context, viewerID, targetID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $2
			  AND NOT EXISTS (
				SELECT 1 FROM blocks b
				WHERE (b.blocker_user_id = $1 AND b.blocked_user_id = $2)
				   OR (b.blocker_user_id = $2 AND b.blocked_user_id = $1)
			  )
			  AND (
				p.is_visible
				OR EXISTS (
					SELECT 1 FROM matches m
					WHERE m.ended_at IS NULL
					  AND m.user_a_id = LEAST($1::uuid, $2::uuid)
					  AND m.user_b_id = GREATEST($1::uuid, $2::uuid)
				)
			  )
		)
	`, viewerID, targetID).Scan(&ok)
	return ok, err
}

// LoadProfiles fetches profile rows for userIDs with the distance as seen from viewerID.
func (r *PGRepository) LoadProfiles(ctx context.Context, viewerID string, userIDs []string) ([]StoredProfile, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.city, p.show_distance,
		       u.is_demo, u.last_active_at,
		       CASE WHEN p.show_distance AND v.lat_approx IS NOT NULL AND p.lat_approx IS NOT NULL
		            THEN approx_distance_km(v.lat_approx, v.lng_approx, p.lat_approx, p.lng_approx) END
		FROM profiles p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN profiles v ON v.user_id = $1
		WHERE p.user_id = ANY($2::uuid[])
	`, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (StoredProfile, error) {
		var p StoredProfile
		err := row.Scan(&p.UserID, &p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.City, &p.ShowDistance,
			&p.IsDemo, &p.LastActiveAt, &p.DistanceKm)
		return p, err
	})
}

func (r *PGRepository) PhotosByUser(ctx context.Context, userIDs []string) (map[string][]StoredPhoto, error) {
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

func (r *PGRepository) InterestsByUser(ctx context.Context, userIDs []string) (map[string][]Interest, error) {
	out := make(map[string][]Interest, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT ui.user_id, i.id, i.slug, i.label
		FROM user_interests ui JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = ANY($1::uuid[])
		ORDER BY ui.user_id, i.label
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var userID string
		var i Interest
		if err := rows.Scan(&userID, &i.ID, &i.Slug, &i.Label); err != nil {
			return nil, err
		}
		out[userID] = append(out[userID], i)
	}
	return out, rows.Err()
}
