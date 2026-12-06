package matching

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProfileIncomplete = errors.New("profile incomplete")
	ErrTargetUnavailable = errors.New("target unavailable")
	ErrAlreadySwiped     = errors.New("already swiped")
	ErrMatchNotFound     = errors.New("match not found")
)

type Repository interface {
	LoadSeeker(ctx context.Context, userID string) (Seeker, error)
	Candidates(ctx context.Context, s Seeker, now time.Time, includeDemo bool, limit int) ([]Candidate, error)
	Swipe(ctx context.Context, swiperID, targetID, direction string) (SwipeResult, error)
	DeleteMatch(ctx context.Context, userID, matchID string) (otherUserID string, err error)
	MatchCreatedAt(ctx context.Context, matchID string) (time.Time, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

func (r *PGRepository) LoadSeeker(ctx context.Context, userID string) (Seeker, error) {
	var s Seeker
	var ageMin, ageMax, distance int16
	err := r.dbPool.QueryRow(ctx, `
		SELECT p.user_id, p.gender, p.birth_date, p.interested_in, p.age_min, p.age_max, p.max_distance_km,
		       p.latitude, p.longitude,
		       EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
		FROM profiles p
		WHERE p.user_id = $1
	`, userID).Scan(&s.UserID, &s.Gender, &s.BirthDate, &s.InterestedIn, &ageMin, &ageMax, &distance,
		&s.Latitude, &s.Longitude, &s.HasPhoto)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Seeker{}, ErrProfileIncomplete
		}
		return Seeker{}, err
	}
	s.AgeMin, s.AgeMax, s.MaxDistanceKm = int(ageMin), int(ageMax), int(distance)
	return s, nil
}

// birthBounds converts an age range into an inclusive birth-date range.
func birthBounds(now time.Time, ageMin, ageMax int) (earliest, latest time.Time) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	latest = today.AddDate(-ageMin, 0, 0)
	earliest = today.AddDate(-(ageMax + 1), 0, 1)
	return earliest, latest
}

// Candidates enforces every hard constraint in SQL: mutual gender and age
// preferences, distance, complete profiles, no previous swipe and no block in
// either direction. Ranking is left to the Ranker.
func (r *PGRepository) Candidates(ctx context.Context, s Seeker, now time.Time, includeDemo bool, limit int) ([]Candidate, error) {
	earliest, latest := birthBounds(now, s.AgeMin, s.AgeMax)
	seekerAge := ageAt(s.BirthDate, now)

	var lat, lon, dLat, dLon any
	if s.Latitude != nil && s.Longitude != nil {
		lat, lon = *s.Latitude, *s.Longitude
		dLat = float64(s.MaxDistanceKm) / 111.0
		cosLat := math.Cos(*s.Latitude * math.Pi / 180)
		if cosLat < 0.01 {
			dLon = 360.0
		} else {
			dLon = math.Min(360, float64(s.MaxDistanceKm)/(111.0*cosLat))
		}
	}

	rows, err := r.dbPool.Query(ctx, `
		WITH pool AS (
			SELECT p.user_id, p.latitude, p.longitude, p.last_active_at
			FROM profiles p
			JOIN users u ON u.id = p.user_id
			WHERE p.user_id <> $1
			  AND p.is_visible
			  AND ($12 OR NOT u.is_demo)
			  AND p.gender = ANY($2::text[])
			  AND $3 = ANY(p.interested_in)
			  AND p.birth_date BETWEEN $4 AND $5
			  AND $6 BETWEEN p.age_min AND p.age_max
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
			  AND NOT EXISTS (SELECT 1 FROM swipes sw WHERE sw.swiper_id = $1 AND sw.target_id = p.user_id)
			  AND NOT EXISTS (
				SELECT 1 FROM blocks b
				WHERE (b.blocker_id = $1 AND b.blocked_id = p.user_id)
				   OR (b.blocker_id = p.user_id AND b.blocked_id = $1)
			  )
			  AND (
				$7::double precision IS NULL
				OR p.latitude IS NULL
				OR (
					p.latitude BETWEEN $7 - $9::double precision AND $7 + $9::double precision
					AND (
						$10::double precision >= 360
						OR (p.longitude BETWEEN $8 - $10::double precision AND $8 + $10::double precision)
						OR (p.longitude + 360 BETWEEN $8 - $10::double precision AND $8 + $10::double precision)
						OR (p.longitude - 360 BETWEEN $8 - $10::double precision AND $8 + $10::double precision)
					)
				)
			  )
			ORDER BY p.last_active_at DESC
			LIMIT $11
		)
		SELECT
			pool.user_id,
			EXISTS (
				SELECT 1 FROM swipes sl
				WHERE sl.swiper_id = pool.user_id AND sl.target_id = $1 AND sl.direction = 'like'
			) AS liked_me,
			(
				SELECT COUNT(*) FROM user_interests mine
				JOIN user_interests theirs ON theirs.interest_slug = mine.interest_slug
				WHERE mine.user_id = $1 AND theirs.user_id = pool.user_id
			) AS shared,
			CASE WHEN $7::double precision IS NULL OR pool.latitude IS NULL THEN NULL ELSE
				6371 * 2 * asin(sqrt(
					power(sin(radians(pool.latitude - $7) / 2), 2)
					+ cos(radians($7)) * cos(radians(pool.latitude)) * power(sin(radians(pool.longitude - $8) / 2), 2)
				))
			END AS distance_km,
			pool.last_active_at
		FROM pool
	`, s.UserID, s.InterestedIn, s.Gender, earliest, latest, seekerAge, lat, lon, dLat, dLon, limit, includeDemo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Candidate, 0, limit)
	for rows.Next() {
		var c Candidate
		var shared int64
		if err := rows.Scan(&c.UserID, &c.LikedMe, &shared, &c.DistanceKm, &c.LastActiveAt); err != nil {
			return nil, err
		}
		c.SharedInterests = int(shared)
		if c.DistanceKm != nil && *c.DistanceKm > float64(s.MaxDistanceKm) {
			continue // bounding box is a prefilter; the great-circle distance decides
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Swipe records a like/pass and creates the match atomically when the like is
// reciprocal. A per-pair advisory lock makes simultaneous mutual likes produce
// exactly one match; the primary key on swipes rejects repeated swipes.
func (r *PGRepository) Swipe(ctx context.Context, swiperID, targetID, direction string) (SwipeResult, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return SwipeResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	low, high := orderedPair(swiperID, targetID)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, low+":"+high); err != nil {
		return SwipeResult{}, err
	}

	var available bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM profiles p
			WHERE p.user_id = $2
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
			  AND NOT EXISTS (
				SELECT 1 FROM blocks b
				WHERE (b.blocker_id = $1 AND b.blocked_id = $2)
				   OR (b.blocker_id = $2 AND b.blocked_id = $1)
			  )
		)
	`, swiperID, targetID).Scan(&available); err != nil {
		return SwipeResult{}, err
	}
	if !available {
		return SwipeResult{}, ErrTargetUnavailable
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, direction)
		VALUES ($1, $2, $3)
		ON CONFLICT (swiper_id, target_id) DO NOTHING
	`, swiperID, targetID, direction)
	if err != nil {
		return SwipeResult{}, err
	}
	if tag.RowsAffected() == 0 {
		return SwipeResult{}, ErrAlreadySwiped
	}

	result := SwipeResult{}
	if direction == DirectionLike {
		var reciprocal bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM swipes WHERE swiper_id = $2 AND target_id = $1 AND direction = 'like'
			)
		`, swiperID, targetID).Scan(&reciprocal); err != nil {
			return SwipeResult{}, err
		}
		if reciprocal {
			if err := tx.QueryRow(ctx, `
				INSERT INTO matches (user_a_id, user_b_id) VALUES ($1, $2)
				ON CONFLICT (user_a_id, user_b_id) DO UPDATE SET user_a_id = EXCLUDED.user_a_id
				RETURNING id
			`, low, high).Scan(&result.MatchID); err != nil {
				return SwipeResult{}, err
			}
			if err := tx.QueryRow(ctx, `
				INSERT INTO conversations (match_id) VALUES ($1)
				ON CONFLICT (match_id) DO UPDATE SET match_id = EXCLUDED.match_id
				RETURNING id
			`, result.MatchID).Scan(&result.ConversationID); err != nil {
				return SwipeResult{}, err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO conversation_participants (conversation_id, user_id)
				VALUES ($1, $2), ($1, $3)
				ON CONFLICT DO NOTHING
			`, result.ConversationID, low, high); err != nil {
				return SwipeResult{}, err
			}
			result.Matched = true
		}
	}

	return result, tx.Commit(ctx)
}

// DeleteMatch (unmatch) removes the match and, by cascade, the conversation.
// Swipes are kept so the two members never reappear to each other.
func (r *PGRepository) DeleteMatch(ctx context.Context, userID, matchID string) (string, error) {
	var a, b string
	err := r.dbPool.QueryRow(ctx, `
		DELETE FROM matches
		WHERE id = $1 AND (user_a_id = $2 OR user_b_id = $2)
		RETURNING user_a_id, user_b_id
	`, matchID, userID).Scan(&a, &b)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrMatchNotFound
		}
		return "", err
	}
	if a == userID {
		return b, nil
	}
	return a, nil
}

func (r *PGRepository) MatchCreatedAt(ctx context.Context, matchID string) (time.Time, error) {
	var t time.Time
	err := r.dbPool.QueryRow(ctx, `SELECT created_at FROM matches WHERE id = $1`, matchID).Scan(&t)
	return t, err
}

func orderedPair(a, b string) (string, string) {
	if a < b {
		return a, b
	}
	return b, a
}

func ageAt(birthDate, now time.Time) int {
	years := now.Year() - birthDate.Year()
	if now.Month() < birthDate.Month() || (now.Month() == birthDate.Month() && now.Day() < birthDate.Day()) {
		years--
	}
	return years
}
