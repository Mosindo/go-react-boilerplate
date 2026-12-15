package matching

import (
	"context"
	"errors"
	"strings"

	"example.com/api/internal/features/profiles"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	IsProfileComplete(ctx context.Context, userID string) (bool, error)
	Candidates(ctx context.Context, userID string, poolSize int) ([]Candidate, error)
	IsEligibleTarget(ctx context.Context, userID, targetID string) (bool, error)
	RecordSwipe(ctx context.Context, swiperID, targetID, action string) (*CreatedMatch, error)
	ListMatches(ctx context.Context, userID string, limit, offset int) ([]StoredMatchRow, error)
	DeleteMatch(ctx context.Context, userID, matchID string) (otherUserID string, err error)
	FirstName(ctx context.Context, userID string) (string, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) IsProfileComplete(ctx context.Context, userID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			JOIN preferences pr ON pr.user_id = p.user_id
			WHERE p.user_id = $1 AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
		)
	`, userID).Scan(&ok)
	return ok, err
}

// mutualFitSQL selects profiles `c` that fit the viewer `me` and vice versa
// (gender preferences, age ranges both ways), are discoverable, have a photo
// and are not blocked in either direction.
const mutualFitSQL = `
	WITH me AS (
		SELECT p.user_id, p.gender, p.birthdate, p.latitude, p.longitude,
		       pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km
		FROM profiles p
		JOIN preferences pr ON pr.user_id = p.user_id
		WHERE p.user_id = $1
	)
	SELECT c.user_id, d.distance_km, shared.n, liked.v, u.last_active_at
	FROM me
	JOIN profiles c
	  ON c.user_id <> me.user_id
	 AND c.is_visible
	 AND c.moderation_status = 'ok'
	 AND c.gender = ANY (me.interested_in)
	 AND c.birthdate >  (CURRENT_DATE - make_interval(years => me.age_max + 1))::date
	 AND c.birthdate <= (CURRENT_DATE - make_interval(years => me.age_min::int))::date
	JOIN preferences cp
	  ON cp.user_id = c.user_id
	 AND me.gender = ANY (cp.interested_in)
	 AND me.birthdate >  (CURRENT_DATE - make_interval(years => cp.age_max + 1))::date
	 AND me.birthdate <= (CURRENT_DATE - make_interval(years => cp.age_min::int))::date
	JOIN users u ON u.id = c.user_id
	CROSS JOIN LATERAL (SELECT {{distance}} AS distance_km) d
	CROSS JOIN LATERAL (
		SELECT COUNT(*)::int AS n
		FROM user_interests a
		JOIN user_interests b ON b.interest_id = a.interest_id AND b.user_id = me.user_id
		WHERE a.user_id = c.user_id
	) shared
	CROSS JOIN LATERAL (
		SELECT EXISTS (
			SELECT 1 FROM swipes s
			WHERE s.swiper_id = c.user_id AND s.target_id = me.user_id AND s.action = 'like'
		) AS v
	) liked
	WHERE EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
	  AND NOT EXISTS (
		SELECT 1 FROM blocks b
		WHERE (b.blocker_id = me.user_id AND b.blocked_id = c.user_id)
		   OR (b.blocker_id = c.user_id AND b.blocked_id = me.user_id)
	  )
`

func fitQuery() string {
	// Trusted, constant substitution (no user input).
	return strings.ReplaceAll(mutualFitSQL, "{{distance}}", profiles.DistanceSQL("me", "c"))
}

var (
	candidatesSQL = fitQuery() + `
	  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = me.user_id AND s.target_id = c.user_id)
	  AND (d.distance_km IS NULL OR d.distance_km <= me.max_distance_km)
	  AND (
		me.latitude IS NULL OR c.latitude IS NULL
		OR c.latitude BETWEEN me.latitude - me.max_distance_km / 111.0 AND me.latitude + me.max_distance_km / 111.0
	  )
	ORDER BY liked.v DESC, u.last_active_at DESC, c.user_id
	LIMIT $2`

	eligibleSQL = `SELECT EXISTS (` + fitQuery() + ` AND c.user_id = $2)`
)

func (r *PGRepository) Candidates(ctx context.Context, userID string, poolSize int) ([]Candidate, error) {
	rows, err := r.db.Query(ctx, candidatesSQL, userID, poolSize)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Candidate, error) {
		var c Candidate
		err := row.Scan(&c.UserID, &c.DistanceKm, &c.SharedInterests, &c.LikedMe, &c.LastActiveAt)
		return c, err
	})
}

func (r *PGRepository) IsEligibleTarget(ctx context.Context, userID, targetID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, eligibleSQL, userID, targetID).Scan(&ok)
	return ok, err
}

// RecordSwipe stores the swipe and creates the match when the like is
// mutual. A transaction-scoped advisory lock on the pair serializes two
// people liking each other at the same instant, so a mutual like can never
// be missed and never creates two matches.
func (r *PGRepository) RecordSwipe(ctx context.Context, swiperID, targetID, action string) (*CreatedMatch, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtextextended(LEAST($1::text, $2::text) || ':' || GREATEST($1::text, $2::text), 0))
	`, swiperID, targetID); err != nil {
		return nil, err
	}

	// Re-check blocks under the pair lock (safety.block takes the same lock),
	// so a block racing with a like can never leave a match behind.
	var blocked bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM blocks
			WHERE (blocker_id = $1 AND blocked_id = $2) OR (blocker_id = $2 AND blocked_id = $1)
		)
	`, swiperID, targetID).Scan(&blocked); err != nil {
		return nil, err
	}
	if blocked {
		return nil, ErrTargetUnavailable
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, action)
		VALUES ($1, $2, $3)
		ON CONFLICT (swiper_id, target_id) DO NOTHING
	`, swiperID, targetID, action)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrAlreadySwiped
	}

	var created *CreatedMatch
	if action == ActionLike {
		var mutual bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_id = $2 AND target_id = $1 AND action = 'like')
		`, swiperID, targetID).Scan(&mutual); err != nil {
			return nil, err
		}
		if mutual {
			var id string
			err := tx.QueryRow(ctx, `
				INSERT INTO matches (user_a_id, user_b_id)
				VALUES (LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid))
				ON CONFLICT (user_a_id, user_b_id) DO NOTHING
				RETURNING id
			`, swiperID, targetID).Scan(&id)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return nil, err
			}
			if id != "" {
				if _, err := tx.Exec(ctx, `
					INSERT INTO match_members (match_id, user_id) VALUES ($1, $2), ($1, $3)
				`, id, swiperID, targetID); err != nil {
					return nil, err
				}
				created = &CreatedMatch{ID: id}
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return created, nil
}

func (r *PGRepository) ListMatches(ctx context.Context, userID string, limit, offset int) ([]StoredMatchRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT m.id, m.created_at,
		       other.user_id, other.first_name, other.birthdate, u.is_demo,
		       ph.storage_key,
		       lm.body, lm.sender_id, lm.created_at,
		       (
				SELECT COUNT(*)::int FROM messages x
				WHERE x.match_id = m.id
				  AND x.sender_id <> $1
				  AND x.created_at > COALESCE(GREATEST(me.last_read_at, me.hidden_at), '-infinity'::timestamptz)
		       ),
		       om.last_read_at
		FROM match_members me
		JOIN matches m ON m.id = me.match_id
		JOIN match_members om ON om.match_id = m.id AND om.user_id <> me.user_id
		JOIN profiles other ON other.user_id = om.user_id
		JOIN users u ON u.id = om.user_id
		LEFT JOIN LATERAL (
			SELECT storage_key FROM photos WHERE user_id = om.user_id ORDER BY position LIMIT 1
		) ph ON TRUE
		LEFT JOIN LATERAL (
			SELECT body, sender_id, created_at FROM messages
			WHERE match_id = m.id AND (me.hidden_at IS NULL OR created_at > me.hidden_at)
			ORDER BY created_at DESC, id DESC
			LIMIT 1
		) lm ON TRUE
		WHERE me.user_id = $1
		  AND (me.hidden_at IS NULL OR (m.last_message_at IS NOT NULL AND m.last_message_at > me.hidden_at))
		ORDER BY COALESCE(m.last_message_at, m.created_at) DESC, m.id DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (StoredMatchRow, error) {
		var m StoredMatchRow
		err := row.Scan(&m.ID, &m.CreatedAt, &m.OtherUserID, &m.OtherFirstName, &m.OtherBirthdate, &m.OtherIsDemo,
			&m.OtherPhotoKey, &m.LastBody, &m.LastSenderID, &m.LastCreatedAt, &m.UnreadCount, &m.OtherLastReadAt)
		return m, err
	})
}

func (r *PGRepository) DeleteMatch(ctx context.Context, userID, matchID string) (string, error) {
	var other string
	err := r.db.QueryRow(ctx, `
		DELETE FROM matches
		WHERE id = $1 AND (user_a_id = $2 OR user_b_id = $2)
		RETURNING CASE WHEN user_a_id = $2 THEN user_b_id ELSE user_a_id END
	`, matchID, userID).Scan(&other)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrMatchNotFound
	}
	return other, err
}

func (r *PGRepository) FirstName(ctx context.Context, userID string) (string, error) {
	var name string
	err := r.db.QueryRow(ctx, `SELECT first_name FROM profiles WHERE user_id = $1`, userID).Scan(&name)
	return name, err
}
