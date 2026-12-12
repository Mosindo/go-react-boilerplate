package discovery

import (
	"context"
	"errors"

	"example.com/api/internal/features/notifications"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProfileIncomplete = errors.New("profile incomplete")
	ErrTargetNotFound    = errors.New("profile not found")
	ErrAlreadySwiped     = errors.New("already swiped")
)

type Repository interface {
	ProfileCompleted(ctx context.Context, userID string) (bool, error)
	TouchActivity(ctx context.Context, userID string) error
	Candidates(ctx context.Context, viewerID string, limit int) ([]Candidate, int, error)
	Swipe(ctx context.Context, viewerID, targetID, action string) (SwipeResult, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

func (r *PGRepository) ProfileCompleted(ctx context.Context, userID string) (bool, error) {
	var ok bool
	err := r.dbPool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM profiles WHERE user_id = $1)
		   AND EXISTS (SELECT 1 FROM photos WHERE user_id = $1)
	`, userID).Scan(&ok)
	return ok, err
}

func (r *PGRepository) TouchActivity(ctx context.Context, userID string) error {
	_, err := r.dbPool.Exec(ctx, `
		UPDATE profiles SET last_active_at = NOW()
		WHERE user_id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}

// eligibility holds the mutual rules shared by discovery and swipes:
// visible profile with a photo, no block in either direction, and both users
// match each other's gender and age preferences. "me" and "c" are aliases for
// the viewer and candidate profiles, "mp" and "cp" for their preferences.
const eligibility = `
	c.user_id <> me.user_id
	AND c.is_visible
	AND c.gender = ANY(mp.interested_in)
	AND me.gender = ANY(cp.interested_in)
	AND c.birthdate <= (CURRENT_DATE - make_interval(years => mp.min_age::int))
	AND c.birthdate >  (CURRENT_DATE - make_interval(years => mp.max_age::int + 1))
	AND me.birthdate <= (CURRENT_DATE - make_interval(years => cp.min_age::int))
	AND me.birthdate >  (CURRENT_DATE - make_interval(years => cp.max_age::int + 1))
	AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
	AND NOT EXISTS (
		SELECT 1 FROM blocks b
		WHERE (b.blocker_id = me.user_id AND b.blocked_id = c.user_id)
		   OR (b.blocker_id = c.user_id AND b.blocked_id = me.user_id)
	)`

// Candidates returns up to `limit` eligible, not-yet-swiped profiles, plus the
// viewer's maximum distance. Distance filtering applies when the viewer shared
// a location; the candidate's own maximum distance is respected too.
func (r *PGRepository) Candidates(ctx context.Context, viewerID string, limit int) ([]Candidate, int, error) {
	rows, err := r.dbPool.Query(ctx, `
		WITH d AS (
			SELECT c.user_id, c.last_active_at,
			       CASE WHEN me.latitude IS NOT NULL AND c.latitude IS NOT NULL
			            THEN lueur_distance_km(me.latitude::float8, me.longitude::float8, c.latitude::float8, c.longitude::float8)
			       END AS distance_km,
			       mp.max_distance_km AS my_max, cp.max_distance_km AS their_max,
			       me.latitude IS NOT NULL AS viewer_located
			FROM profiles me
			JOIN preferences mp ON mp.user_id = me.user_id
			JOIN profiles c ON TRUE
			JOIN preferences cp ON cp.user_id = c.user_id
			WHERE me.user_id = $1
			  AND `+eligibility+`
			  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = me.user_id AND s.target_id = c.user_id)
			  AND (me.latitude IS NULL OR (
			        c.latitude IS NOT NULL
			        AND c.latitude BETWEEN me.latitude - (mp.max_distance_km / 111.0) AND me.latitude + (mp.max_distance_km / 111.0)
			  ))
		)
		SELECT d.user_id, d.last_active_at, d.distance_km, d.my_max,
		       (SELECT COUNT(*) FROM user_interests ui
		          JOIN user_interests mi ON mi.interest_id = ui.interest_id AND mi.user_id = $1
		         WHERE ui.user_id = d.user_id) AS shared,
		       EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = d.user_id AND s.target_id = $1 AND s.action = 'like') AS liked_me
		FROM d
		WHERE NOT d.viewer_located OR d.distance_km <= LEAST(d.my_max, d.their_max)
		ORDER BY d.last_active_at DESC
		LIMIT $2
	`, viewerID, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var list []Candidate
	maxDistance := 0
	for rows.Next() {
		var c Candidate
		if err := rows.Scan(&c.UserID, &c.LastActiveAt, &c.DistanceKm, &maxDistance, &c.SharedInterests, &c.LikedViewer); err != nil {
			return nil, 0, err
		}
		list = append(list, c)
	}
	return list, maxDistance, rows.Err()
}

// Swipe records a like or pass. When both users liked each other it creates
// the match, the conversation membership rows and both notifications in the
// same transaction. A per-pair advisory lock prevents two simultaneous likes
// from both missing each other.
func (r *PGRepository) Swipe(ctx context.Context, viewerID, targetID, action string) (SwipeResult, error) {
	var result SwipeResult
	err := pgx.BeginFunc(ctx, r.dbPool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			SELECT pg_advisory_xact_lock(hashtext('swipe:' || LEAST($1::text, $2::text) || ':' || GREATEST($1::text, $2::text)))
		`, viewerID, targetID); err != nil {
			return err
		}

		var viewerName, targetName string
		err := tx.QueryRow(ctx, `
			SELECT me.first_name, c.first_name
			FROM profiles me
			JOIN preferences mp ON mp.user_id = me.user_id
			JOIN profiles c ON c.user_id = $2
			JOIN preferences cp ON cp.user_id = c.user_id
			WHERE me.user_id = $1 AND `+eligibility, viewerID, targetID).Scan(&viewerName, &targetName)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTargetNotFound
		}
		if err != nil {
			return err
		}

		tag, err := tx.Exec(ctx, `
			INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, $3)
			ON CONFLICT (swiper_id, target_id) DO NOTHING
		`, viewerID, targetID, action)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrAlreadySwiped
		}
		if action != ActionLike {
			return nil
		}

		var reciprocal bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_id = $2 AND target_id = $1 AND action = 'like')
		`, viewerID, targetID).Scan(&reciprocal); err != nil {
			return err
		}
		if !reciprocal {
			return nil
		}

		if err := tx.QueryRow(ctx, `
			INSERT INTO matches (user_low, user_high)
			VALUES (LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid))
			ON CONFLICT (user_low, user_high) DO UPDATE SET user_low = EXCLUDED.user_low
			RETURNING id
		`, viewerID, targetID).Scan(&result.MatchID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO conversation_members (match_id, user_id) VALUES ($1, $2), ($1, $3)
			ON CONFLICT DO NOTHING
		`, result.MatchID, viewerID, targetID); err != nil {
			return err
		}
		for _, n := range []notifications.New{
			{UserID: viewerID, Type: notifications.TypeMatch, Title: "It's a match!", Body: "You and " + targetName + " liked each other.", Data: notifications.Data{MatchID: result.MatchID, UserID: targetID}},
			{UserID: targetID, Type: notifications.TypeMatch, Title: "It's a match!", Body: "You and " + viewerName + " liked each other.", Data: notifications.Data{MatchID: result.MatchID, UserID: viewerID}},
		} {
			created, err := notifications.Insert(ctx, tx, n)
			if err != nil {
				return err
			}
			result.Notifications = append(result.Notifications, created)
		}
		return nil
	})
	return result, err
}
