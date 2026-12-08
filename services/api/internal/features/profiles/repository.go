package profiles

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRepositoryNotFound       = errors.New("profile not found")
	ErrRepositoryUnknownInterst = errors.New("unknown interest id")
)

type StoredPhoto struct {
	ID         string
	UserID     string
	StorageKey string
	Position   int
	Width      int
	Height     int
}

type Repository interface {
	GetProfile(ctx context.Context, userID string) (StoredProfile, error)
	GetProfiles(ctx context.Context, userIDs []string) (map[string]StoredProfile, error)
	UpdateProfile(ctx context.Context, userID string, update ProfileUpdate) error
	GetPreferences(ctx context.Context, userID string) (Preferences, error)
	UpdatePreferences(ctx context.Context, userID string, prefs Preferences) error
	ListInterests(ctx context.Context) ([]Interest, error)
	SetUserInterests(ctx context.Context, userID string, interestIDs []int) error
	InterestsByUsers(ctx context.Context, userIDs []string) (map[string][]Interest, error)
	PhotosByUsers(ctx context.Context, userIDs []string) (map[string][]StoredPhoto, error)
	UpdateLocation(ctx context.Context, userID string, lat, lng *float64) error
	UpdatePrivacy(ctx context.Context, userID string, isVisible, showDistance bool) error
	CanView(ctx context.Context, viewerID, targetID string) (bool, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

const profileColumns = `
	p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.height_cm,
	p.relationship_goal, p.city, p.approx_lat, p.approx_lng, p.is_visible, p.show_distance,
	(SELECT COUNT(*) FROM photos ph WHERE ph.user_id = p.user_id)::int
`

func scanProfile(row pgx.Row) (StoredProfile, error) {
	var p StoredProfile
	var height *int16
	err := row.Scan(&p.UserID, &p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.JobTitle, &height,
		&p.RelationshipGoal, &p.City, &p.Lat, &p.Lng, &p.IsVisible, &p.ShowDistance, &p.PhotoCount)
	if height != nil {
		h := int(*height)
		p.HeightCm = &h
	}
	return p, err
}

func (r *PGRepository) GetProfile(ctx context.Context, userID string) (StoredProfile, error) {
	p, err := scanProfile(r.db.QueryRow(ctx, `SELECT `+profileColumns+` FROM profiles p WHERE p.user_id = $1`, userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StoredProfile{}, ErrRepositoryNotFound
		}
		return StoredProfile{}, err
	}
	return p, nil
}

func (r *PGRepository) GetProfiles(ctx context.Context, userIDs []string) (map[string]StoredProfile, error) {
	out := make(map[string]StoredProfile, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.db.Query(ctx, `SELECT `+profileColumns+` FROM profiles p WHERE p.user_id = ANY($1::uuid[])`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		out[p.UserID] = p
	}
	return out, rows.Err()
}

func (r *PGRepository) UpdateProfile(ctx context.Context, userID string, u ProfileUpdate) error {
	_, err := r.db.Exec(ctx, `
		UPDATE profiles
		SET first_name = $2, birthdate = $3, gender = $4, bio = $5, job_title = $6,
		    height_cm = $7, relationship_goal = $8, city = $9, updated_at = NOW()
		WHERE user_id = $1
	`, userID, u.FirstName, u.Birthdate, u.Gender, u.Bio, u.JobTitle, u.HeightCm, u.RelationshipGoal, u.City)
	return err
}

func (r *PGRepository) GetPreferences(ctx context.Context, userID string) (Preferences, error) {
	var p Preferences
	var ageMin, ageMax, dist int16
	err := r.db.QueryRow(ctx, `
		SELECT interested_in, age_min, age_max, max_distance_km FROM preferences WHERE user_id = $1
	`, userID).Scan(&p.InterestedIn, &ageMin, &ageMax, &dist)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Preferences{}, ErrRepositoryNotFound
		}
		return Preferences{}, err
	}
	p.AgeMin, p.AgeMax, p.MaxDistanceKm = int(ageMin), int(ageMax), int(dist)
	return p, nil
}

func (r *PGRepository) UpdatePreferences(ctx context.Context, userID string, p Preferences) error {
	_, err := r.db.Exec(ctx, `
		UPDATE preferences
		SET interested_in = $2, age_min = $3, age_max = $4, max_distance_km = $5, updated_at = NOW()
		WHERE user_id = $1
	`, userID, p.InterestedIn, p.AgeMin, p.AgeMax, p.MaxDistanceKm)
	return err
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.db.Query(ctx, `SELECT id, slug, label FROM interests ORDER BY label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Interest{}
	for rows.Next() {
		var i Interest
		if err := rows.Scan(&i.ID, &i.Slug, &i.Label); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func (r *PGRepository) SetUserInterests(ctx context.Context, userID string, ids []int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if len(ids) > 0 {
		tag, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id)
			SELECT $1, i.id FROM interests i WHERE i.id = ANY($2::smallint[])
		`, userID, ids)
		if err != nil {
			return err
		}
		if int(tag.RowsAffected()) != len(ids) {
			return ErrRepositoryUnknownInterst
		}
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) InterestsByUsers(ctx context.Context, userIDs []string) (map[string][]Interest, error) {
	out := make(map[string][]Interest, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.db.Query(ctx, `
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
		var uid string
		var i Interest
		if err := rows.Scan(&uid, &i.ID, &i.Slug, &i.Label); err != nil {
			return nil, err
		}
		out[uid] = append(out[uid], i)
	}
	return out, rows.Err()
}

func (r *PGRepository) PhotosByUsers(ctx context.Context, userIDs []string) (map[string][]StoredPhoto, error) {
	out := make(map[string][]StoredPhoto, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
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
	for rows.Next() {
		var p StoredPhoto
		var pos int16
		if err := rows.Scan(&p.ID, &p.UserID, &p.StorageKey, &pos, &p.Width, &p.Height); err != nil {
			return nil, err
		}
		p.Position = int(pos)
		out[p.UserID] = append(out[p.UserID], p)
	}
	return out, rows.Err()
}

func (r *PGRepository) UpdateLocation(ctx context.Context, userID string, lat, lng *float64) error {
	var updatedAt *time.Time
	if lat != nil {
		now := time.Now()
		updatedAt = &now
	}
	_, err := r.db.Exec(ctx, `
		UPDATE profiles SET approx_lat = $2, approx_lng = $3, location_updated_at = $4, updated_at = NOW()
		WHERE user_id = $1
	`, userID, lat, lng, updatedAt)
	return err
}

func (r *PGRepository) UpdatePrivacy(ctx context.Context, userID string, isVisible, showDistance bool) error {
	_, err := r.db.Exec(ctx, `
		UPDATE profiles SET is_visible = $2, show_distance = $3, updated_at = NOW() WHERE user_id = $1
	`, userID, isVisible, showDistance)
	return err
}

// CanView: a profile is viewable when nobody blocked anybody, and the target is
// either discoverable (complete + visible) or currently matched with the viewer.
func (r *PGRepository) CanView(ctx context.Context, viewerID, targetID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT
			NOT EXISTS (
				SELECT 1 FROM blocks b
				WHERE (b.blocker_id = $1 AND b.blocked_id = $2) OR (b.blocker_id = $2 AND b.blocked_id = $1)
			)
			AND (
				EXISTS (
					SELECT 1 FROM profiles p
					WHERE p.user_id = $2 AND p.is_visible AND p.first_name <> ''
					  AND p.birthdate IS NOT NULL AND p.gender IS NOT NULL
					  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
				)
				OR EXISTS (
					SELECT 1 FROM matches m
					WHERE m.ended_at IS NULL
					  AND m.user_low_id = LEAST($1::uuid, $2::uuid) AND m.user_high_id = GREATEST($1::uuid, $2::uuid)
				)
			)
	`, viewerID, targetID).Scan(&ok)
	return ok, err
}
