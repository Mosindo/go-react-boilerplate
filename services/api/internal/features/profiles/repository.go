package profiles

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	GetProfile(ctx context.Context, userID string) (Profile, error)
	UpsertProfile(ctx context.Context, userID string, in ProfileInput, birthdate time.Time) error
	GetPreferences(ctx context.Context, userID string) (Preferences, error)
	UpdatePreferences(ctx context.Context, userID string, p Preferences) error
	UpdatePrivacy(ctx context.Context, userID string, isVisible, hideDistance *bool) error
	UpdateLocation(ctx context.Context, userID string, lat, lon float64) error
	ClearLocation(ctx context.Context, userID string) error
	ListInterests(ctx context.Context) ([]Interest, error)
	CanView(ctx context.Context, viewerID, targetID string) (bool, error)
	LoadCards(ctx context.Context, viewerID string, userIDs []string) ([]Card, error)
	FirstName(ctx context.Context, userID string) (string, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// interestsJSON aggregates a user's interests; "shared" flags the ones the
// viewer ($1) also has, so clients can highlight common ground.
const interestsJSON = `
	COALESCE((
		SELECT json_agg(json_build_object(
			'id', i.id, 'slug', i.slug, 'label', i.label,
			'shared', EXISTS (SELECT 1 FROM user_interests vi WHERE vi.user_id = $1 AND vi.interest_id = i.id AND vi.user_id <> p.user_id)
		) ORDER BY i.label)
		FROM user_interests ui
		JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = p.user_id
	), '[]'::json)`

const photoIDsArray = `
	COALESCE((SELECT array_agg(ph.id::text ORDER BY ph.position) FROM photos ph WHERE ph.user_id = p.user_id), '{}'::text[])`

func (r *PGRepository) GetProfile(ctx context.Context, userID string) (Profile, error) {
	var p Profile
	var interests []byte
	err := r.db.QueryRow(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city, p.relationship_goal,
		       p.latitude IS NOT NULL, p.is_visible, p.hide_distance, p.created_at, p.updated_at,
		       `+photoIDsArray+`, `+interestsJSON+`
		FROM profiles p
		WHERE p.user_id = $1
	`, userID).Scan(&p.UserID, &p.FirstName, &p.Birthdate, &p.Gender, &p.Bio, &p.JobTitle, &p.City, &p.RelationshipGoal,
		&p.HasLocation, &p.IsVisible, &p.HideDistance, &p.CreatedAt, &p.UpdatedAt, &p.PhotoIDs, &interests)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Profile{}, ErrProfileNotFound
		}
		return Profile{}, err
	}
	if err := json.Unmarshal(interests, &p.Interests); err != nil {
		return Profile{}, err
	}
	return p, nil
}

func (r *PGRepository) UpsertProfile(ctx context.Context, userID string, in ProfileInput, birthdate time.Time) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, city, relationship_goal)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (user_id) DO UPDATE SET
			first_name = EXCLUDED.first_name,
			gender = EXCLUDED.gender,
			bio = EXCLUDED.bio,
			job_title = EXCLUDED.job_title,
			city = EXCLUDED.city,
			relationship_goal = EXCLUDED.relationship_goal,
			updated_at = NOW()
	`, userID, in.FirstName, birthdate, in.Gender, in.Bio, in.JobTitle, in.City, in.RelationshipGoal); err != nil {
		return err
	}

	// Sensible defaults so a fresh profile is immediately discoverable;
	// onboarding then lets the member refine them.
	if _, err := tx.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, min_age, max_age, max_distance_km)
		VALUES ($1, ARRAY['woman', 'man', 'nonbinary']::text[], 18, 99, $2)
		ON CONFLICT (user_id) DO NOTHING
	`, userID, DefaultDistance); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if len(in.InterestIDs) > 0 {
		ids := make([]int16, len(in.InterestIDs))
		for i, id := range in.InterestIDs {
			ids[i] = int16(id)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id)
			SELECT $1, unnest($2::smallint[])
		`, userID, ids); err != nil {
			if isForeignKeyViolation(err) {
				return ErrUnknownInterest
			}
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) GetPreferences(ctx context.Context, userID string) (Preferences, error) {
	var p Preferences
	err := r.db.QueryRow(ctx, `
		SELECT interested_in, min_age, max_age, max_distance_km, notify_matches, notify_messages
		FROM preferences WHERE user_id = $1
	`, userID).Scan(&p.InterestedIn, &p.MinAge, &p.MaxAge, &p.MaxDistanceKm, &p.NotifyMatches, &p.NotifyMessages)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Preferences{}, ErrProfileNotFound
		}
		return Preferences{}, err
	}
	return p, nil
}

func (r *PGRepository) UpdatePreferences(ctx context.Context, userID string, p Preferences) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE preferences
		SET interested_in = $2, min_age = $3, max_age = $4, max_distance_km = $5,
		    notify_matches = $6, notify_messages = $7, updated_at = NOW()
		WHERE user_id = $1
	`, userID, p.InterestedIn, p.MinAge, p.MaxAge, p.MaxDistanceKm, p.NotifyMatches, p.NotifyMessages)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}

func (r *PGRepository) UpdatePrivacy(ctx context.Context, userID string, isVisible, hideDistance *bool) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE profiles
		SET is_visible = COALESCE($2, is_visible),
		    hide_distance = COALESCE($3, hide_distance),
		    updated_at = NOW()
		WHERE user_id = $1
	`, userID, isVisible, hideDistance)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}

func (r *PGRepository) UpdateLocation(ctx context.Context, userID string, lat, lon float64) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE profiles
		SET latitude = $2, longitude = $3, location_updated_at = NOW(), updated_at = NOW()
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

func (r *PGRepository) ClearLocation(ctx context.Context, userID string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE profiles
		SET latitude = NULL, longitude = NULL, location_updated_at = NULL, updated_at = NOW()
		WHERE user_id = $1
	`, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}

func (r *PGRepository) ListInterests(ctx context.Context) ([]Interest, error) {
	rows, err := r.db.Query(ctx, `SELECT id, slug, label FROM interests ORDER BY label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Interest, 0, 40)
	for rows.Next() {
		var i Interest
		if err := rows.Scan(&i.ID, &i.Slug, &i.Label); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// CanView: a member can open a profile that exists, is not involved in a
// block with them, and is either visible or already matched with them.
func (r *PGRepository) CanView(ctx context.Context, viewerID, targetID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $2
			  AND ($1 = $2 OR (
			    NOT EXISTS (
			      SELECT 1 FROM blocks b
			      WHERE (b.blocker_user_id = $1 AND b.blocked_user_id = $2)
			         OR (b.blocker_user_id = $2 AND b.blocked_user_id = $1)
			    )
			    AND (p.is_visible OR EXISTS (
			      SELECT 1 FROM matches m
			      WHERE m.user_a_id = LEAST($1::uuid, $2::uuid) AND m.user_b_id = GREATEST($1::uuid, $2::uuid)
			        AND m.unmatched_at IS NULL
			    ))
			  ))
		)
	`, viewerID, targetID).Scan(&ok)
	return ok, err
}

// LoadCards loads public cards for userIDs in one query, preserving order.
func (r *PGRepository) LoadCards(ctx context.Context, viewerID string, userIDs []string) ([]Card, error) {
	if len(userIDs) == 0 {
		return []Card{}, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city, p.relationship_goal,
		       CASE WHEN p.hide_distance OR v.latitude IS NULL OR p.latitude IS NULL OR p.user_id = $1 THEN NULL
		            ELSE distance_km(v.latitude, v.longitude, p.latitude, p.longitude) END,
		       `+photoIDsArray+`, `+interestsJSON+`
		FROM unnest($2::uuid[]) WITH ORDINALITY AS ids(user_id, ord)
		JOIN profiles p ON p.user_id = ids.user_id
		LEFT JOIN profiles v ON v.user_id = $1
		ORDER BY ids.ord
	`, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cards := make([]Card, 0, len(userIDs))
	for rows.Next() {
		var c Card
		var interests []byte
		if err := rows.Scan(&c.UserID, &c.FirstName, &c.Birthdate, &c.Gender, &c.Bio, &c.JobTitle, &c.City,
			&c.RelationshipGoal, &c.DistanceKm, &c.PhotoIDs, &interests); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(interests, &c.Interests); err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

func (r *PGRepository) FirstName(ctx context.Context, userID string) (string, error) {
	var name string
	err := r.db.QueryRow(ctx, `SELECT first_name FROM profiles WHERE user_id = $1`, userID).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrProfileNotFound
	}
	return name, err
}
