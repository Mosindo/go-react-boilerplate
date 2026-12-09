package matching

import (
	"context"
	"errors"

	"example.com/api/internal/platform/geo"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRepositoryNotEligible = errors.New("target not eligible")
	ErrRepositoryDuplicate   = errors.New("already swiped")
	ErrRepositoryNotFound    = errors.New("match not found")
)

// meCTE loads the requester's profile and preferences as "me" ($1).
const meCTE = `
WITH me AS (
	SELECT p.user_id, p.gender, p.birthdate, p.latitude, p.longitude,
	       pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km
	FROM profiles p
	JOIN preferences pr ON pr.user_id = p.user_id
	WHERE p.user_id = $1
)`

// eligibleSQL is the single definition of "who may be shown to / liked by
// whom", over aliases me, c (candidate profile) and cp (candidate prefs):
// mutual gender interest, mutual age range, discoverable, has a photo and no
// block in either direction.
const eligibleSQL = `
	c.user_id <> me.user_id
	AND cp.is_discoverable
	AND c.gender = ANY(me.interested_in)
	AND me.gender = ANY(cp.interested_in)
	AND c.birthdate <= (CURRENT_DATE - make_interval(years => me.age_min::int))::date
	AND c.birthdate > (CURRENT_DATE - make_interval(years => me.age_max::int + 1))::date
	AND me.birthdate <= (CURRENT_DATE - make_interval(years => cp.age_min::int))::date
	AND me.birthdate > (CURRENT_DATE - make_interval(years => cp.age_max::int + 1))::date
	AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
	AND NOT EXISTS (
		SELECT 1 FROM blocks b
		WHERE (b.blocker_id = me.user_id AND b.blocked_id = c.user_id)
		   OR (b.blocker_id = c.user_id AND b.blocked_id = me.user_id)
	)`

var distanceSQL = geo.HaversineSQL("me.latitude", "me.longitude", "c.latitude", "c.longitude")

type Repository interface {
	IsReady(ctx context.Context, userID string) (bool, error)
	Candidates(ctx context.Context, userID string, pool int) ([]Candidate, error)
	Swipe(ctx context.Context, userID, targetID, action string) (SwipeOutcome, error)
	Unmatch(ctx context.Context, userID, matchID string) (string, error)
	FirstName(ctx context.Context, userID string) (string, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// IsReady reports whether the user's profile is complete enough to take part
// in discovery.
func (r *PGRepository) IsReady(ctx context.Context, userID string) (bool, error) {
	var ready bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			JOIN preferences pr ON pr.user_id = p.user_id
			WHERE p.user_id = $1
			  AND cardinality(pr.interested_in) > 0
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
		)
	`, userID).Scan(&ready)
	return ready, err
}

func (r *PGRepository) Candidates(ctx context.Context, userID string, pool int) ([]Candidate, error) {
	rows, err := r.db.Query(ctx, meCTE+`
		SELECT c.user_id, c.first_name, c.birthdate, c.gender, c.bio, c.job_title, c.city,
		       u.is_demo, cp.show_distance,
		       CASE WHEN me.latitude IS NOT NULL AND c.latitude IS NOT NULL THEN `+distanceSQL+` END,
		       (SELECT COUNT(*) FROM user_interests ui
		          JOIN user_interests mi ON mi.interest_slug = ui.interest_slug AND mi.user_id = me.user_id
		         WHERE ui.user_id = c.user_id)::int,
		       EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = c.user_id AND s.target_id = me.user_id AND s.action = 'like'),
		       u.last_active_at,
		       me.max_distance_km
		FROM me
		JOIN profiles c ON c.gender = ANY(me.interested_in)
		JOIN preferences cp ON cp.user_id = c.user_id
		JOIN users u ON u.id = c.user_id
		WHERE `+eligibleSQL+`
		  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = me.user_id AND s.target_id = c.user_id)
		  AND (
		    me.latitude IS NULL OR c.latitude IS NULL OR (
		      c.latitude BETWEEN me.latitude - me.max_distance_km / 111.0 AND me.latitude + me.max_distance_km / 111.0
		      AND `+distanceSQL+` <= LEAST(me.max_distance_km, cp.max_distance_km)
		    )
		  )
		ORDER BY u.last_active_at DESC, c.user_id
		LIMIT $2
	`, userID, pool)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Candidate, error) {
		var c Candidate
		err := row.Scan(&c.Card.UserID, &c.Card.FirstName, &c.Card.Birthdate, &c.Card.Gender, &c.Card.Bio,
			&c.Card.JobTitle, &c.Card.City, &c.Card.IsDemo, &c.Card.ShowDistance, &c.Card.DistanceKm,
			&c.SharedInterests, &c.LikedMe, &c.LastActiveAt, &c.MaxDistanceKm)
		return c, err
	})
}

// Swipe records a decision and creates the match when the like is mutual.
// A transaction-scoped advisory lock on the (ordered) pair serialises the two
// members' decisions, so simultaneous mutual likes yield exactly one match.
func (r *PGRepository) Swipe(ctx context.Context, userID, targetID, action string) (SwipeOutcome, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return SwipeOutcome{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtextextended(LEAST($1::text, $2::text) || ':' || GREATEST($1::text, $2::text), 0))
	`, userID, targetID); err != nil {
		return SwipeOutcome{}, err
	}

	var eligible bool
	if err := tx.QueryRow(ctx, meCTE+`
		SELECT EXISTS (
			SELECT 1 FROM me
			JOIN profiles c ON c.user_id = $2
			JOIN preferences cp ON cp.user_id = c.user_id
			WHERE `+eligibleSQL+`
		)
	`, userID, targetID).Scan(&eligible); err != nil {
		return SwipeOutcome{}, err
	}
	if !eligible {
		return SwipeOutcome{}, ErrRepositoryNotEligible
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, $3)
		ON CONFLICT (swiper_id, target_id) DO NOTHING
	`, userID, targetID, action)
	if err != nil {
		return SwipeOutcome{}, err
	}
	if tag.RowsAffected() == 0 {
		return SwipeOutcome{}, ErrRepositoryDuplicate
	}

	out := SwipeOutcome{}
	if action == ActionLike {
		var mutual bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_id = $2 AND target_id = $1 AND action = 'like')
		`, userID, targetID).Scan(&mutual); err != nil {
			return SwipeOutcome{}, err
		}
		if mutual {
			err := tx.QueryRow(ctx, `
				INSERT INTO matches (user_a_id, user_b_id)
				VALUES (LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid))
				ON CONFLICT (user_a_id, user_b_id) DO NOTHING
				RETURNING id, created_at
			`, userID, targetID).Scan(&out.MatchID, &out.CreatedAt)
			if err != nil {
				return SwipeOutcome{}, err
			}
			if err := tx.QueryRow(ctx, `
				INSERT INTO conversations (match_id) VALUES ($1) RETURNING id
			`, out.MatchID).Scan(&out.ConversationID); err != nil {
				return SwipeOutcome{}, err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO conversation_participants (conversation_id, user_id) VALUES ($1, $2), ($1, $3)
			`, out.ConversationID, userID, targetID); err != nil {
				return SwipeOutcome{}, err
			}
			out.Matched = true
		}
	}
	return out, tx.Commit(ctx)
}

// Unmatch deletes the match (and, by cascade, its conversation) when the
// user is part of it, returning the other member's id.
func (r *PGRepository) Unmatch(ctx context.Context, userID, matchID string) (string, error) {
	var other string
	err := r.db.QueryRow(ctx, `
		DELETE FROM matches
		WHERE id = $1 AND (user_a_id = $2 OR user_b_id = $2)
		RETURNING CASE WHEN user_a_id = $2 THEN user_b_id ELSE user_a_id END
	`, matchID, userID).Scan(&other)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrRepositoryNotFound
	}
	return other, err
}

func (r *PGRepository) FirstName(ctx context.Context, userID string) (string, error) {
	var name string
	err := r.db.QueryRow(ctx, `SELECT first_name FROM profiles WHERE user_id = $1`, userID).Scan(&name)
	return name, err
}
