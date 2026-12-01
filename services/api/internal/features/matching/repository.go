package matching

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRepoProfileIncomplete = errors.New("viewer profile incomplete")
	ErrRepoTargetUnavailable = errors.New("target unavailable")
	ErrRepoAlreadySwiped     = errors.New("already swiped")
	ErrRepoMatchNotFound     = errors.New("match not found")
)

// SwipeResult describes what a swipe produced.
type SwipeResult struct {
	MatchID        string
	ConversationID string
	CreatedAt      time.Time
}

type Repository interface {
	ViewerReady(ctx context.Context, userID string) (bool, error)
	TouchActivity(ctx context.Context, userID string) error
	Candidates(ctx context.Context, userID string, poolSize int) ([]Candidate, error)
	Swipe(ctx context.Context, swiperID, targetID, action string) (*SwipeResult, error)
	ResetPasses(ctx context.Context, userID string) (int64, error)
	ListMatches(ctx context.Context, userID string, limit, offset int) ([]storedMatch, error)
	GetMatch(ctx context.Context, userID, matchID string) (storedMatch, error)
	Unmatch(ctx context.Context, userID, matchID string) (otherUserID string, err error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// ViewerReady: a member needs a profile and at least one photo to use
// discovery (prevents faceless accounts from browsing others).
func (r *PGRepository) ViewerReady(ctx context.Context, userID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM profiles WHERE user_id = $1)
		   AND EXISTS (SELECT 1 FROM photos WHERE user_id = $1)
	`, userID).Scan(&ok)
	return ok, err
}

func (r *PGRepository) TouchActivity(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE profiles SET last_active_at = NOW()
		WHERE user_id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}

// Candidates applies every hard filter in SQL: mutual gender and age
// preferences, distance, discoverability, complete profiles, and excludes
// self, already-swiped profiles and blocks in both directions. It returns a
// bounded pool that the Ranker orders.
func (r *PGRepository) Candidates(ctx context.Context, userID string, poolSize int) ([]Candidate, error) {
	rows, err := r.db.Query(ctx, `
		WITH me AS (
			SELECT p.user_id, p.gender, p.birthdate,
			       p.latitude::float8 AS lat, p.longitude::float8 AS lng,
			       COALESCE(pr.interested_in, ARRAY['woman','man','nonbinary']::text[]) AS interested_in,
			       COALESCE(pr.min_age, 18) AS min_age,
			       COALESCE(pr.max_age, 99) AS max_age,
			       COALESCE(pr.max_distance_km, 50) AS max_km
			FROM profiles p
			LEFT JOIN preferences pr ON pr.user_id = p.user_id
			WHERE p.user_id = $1
		), pool AS (
			SELECT c.user_id, c.last_active_at,
			       CASE WHEN me.lat IS NOT NULL AND c.latitude IS NOT NULL THEN
			         2 * 6371 * asin(sqrt(
			           power(sin(radians(c.latitude::float8 - me.lat) / 2), 2) +
			           cos(radians(me.lat)) * cos(radians(c.latitude::float8)) *
			           power(sin(radians(c.longitude::float8 - me.lng) / 2), 2)
			         ))
			       END AS distance_km,
			       me.lat IS NOT NULL AS viewer_located,
			       me.max_km
			FROM me
			JOIN profiles c ON c.user_id <> me.user_id
			JOIN preferences cp ON cp.user_id = c.user_id
			WHERE cp.discoverable
			  AND c.gender = ANY(me.interested_in)
			  AND me.gender = ANY(cp.interested_in)
			  AND c.birthdate >  (CURRENT_DATE - make_interval(years => me.max_age + 1))::date
			  AND c.birthdate <= (CURRENT_DATE - make_interval(years => me.min_age))::date
			  AND me.birthdate >  (CURRENT_DATE - make_interval(years => cp.max_age + 1))::date
			  AND me.birthdate <= (CURRENT_DATE - make_interval(years => cp.min_age))::date
			  AND (
			    me.lat IS NULL
			    OR (
			      c.latitude IS NOT NULL
			      AND c.latitude::float8 BETWEEN me.lat - me.max_km / 111.0 AND me.lat + me.max_km / 111.0
			    )
			  )
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
			  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = me.user_id AND s.target_id = c.user_id)
			  AND NOT EXISTS (
			    SELECT 1 FROM blocks b
			    WHERE (b.blocker_id = me.user_id AND b.blocked_id = c.user_id)
			       OR (b.blocker_id = c.user_id AND b.blocked_id = me.user_id)
			  )
		)
		SELECT user_id, last_active_at, distance_km
		FROM pool
		WHERE NOT viewer_located OR distance_km <= max_km
		ORDER BY last_active_at DESC, user_id
		LIMIT $2
	`, userID, poolSize)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	candidates := make([]Candidate, 0, poolSize)
	ids := make([]string, 0, poolSize)
	for rows.Next() {
		var c Candidate
		var dist sql.NullFloat64
		if err := rows.Scan(&c.UserID, &c.LastActiveAt, &dist); err != nil {
			return nil, err
		}
		if dist.Valid {
			d := dist.Float64
			c.DistanceKm = &d
		}
		candidates = append(candidates, c)
		ids = append(ids, c.UserID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return candidates, nil
	}

	shared := make(map[string]int, len(ids))
	sharedRows, err := r.db.Query(ctx, `
		SELECT b.user_id, COUNT(*)
		FROM user_interests a
		JOIN user_interests b ON b.interest_id = a.interest_id
		WHERE a.user_id = $1 AND b.user_id = ANY($2::uuid[])
		GROUP BY b.user_id
	`, userID, ids)
	if err != nil {
		return nil, err
	}
	for sharedRows.Next() {
		var id string
		var n int
		if err := sharedRows.Scan(&id, &n); err != nil {
			sharedRows.Close()
			return nil, err
		}
		shared[id] = n
	}
	sharedRows.Close()

	likedMe := make(map[string]bool)
	likeRows, err := r.db.Query(ctx, `
		SELECT swiper_id FROM swipes
		WHERE target_id = $1 AND action = 'like' AND swiper_id = ANY($2::uuid[])
	`, userID, ids)
	if err != nil {
		return nil, err
	}
	for likeRows.Next() {
		var id string
		if err := likeRows.Scan(&id); err != nil {
			likeRows.Close()
			return nil, err
		}
		likedMe[id] = true
	}
	likeRows.Close()

	for i := range candidates {
		candidates[i].SharedInterests = shared[candidates[i].UserID]
		candidates[i].LikedViewer = likedMe[candidates[i].UserID]
	}
	return candidates, nil
}

// Swipe records a like/pass and creates the match when the like is mutual.
// A transaction-scoped advisory lock on the (unordered) pair serialises two
// simultaneous mutual likes, so exactly one match is created.
func (r *PGRepository) Swipe(ctx context.Context, swiperID, targetID, action string) (*SwipeResult, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	low, high := orderedPair(swiperID, targetID)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1 || ':' || $2))`, low, high); err != nil {
		return nil, err
	}

	var available bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM profiles WHERE user_id = $2)
		   AND EXISTS (SELECT 1 FROM photos WHERE user_id = $2)
		   AND NOT EXISTS (
		     SELECT 1 FROM blocks
		     WHERE (blocker_id = $1 AND blocked_id = $2) OR (blocker_id = $2 AND blocked_id = $1)
		   )
	`, swiperID, targetID).Scan(&available); err != nil {
		return nil, err
	}
	if !available {
		return nil, ErrRepoTargetUnavailable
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
		return nil, ErrRepoAlreadySwiped
	}

	if action != ActionLike {
		return nil, tx.Commit(ctx)
	}

	var reciprocal bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_id = $1 AND target_id = $2 AND action = 'like')
	`, targetID, swiperID).Scan(&reciprocal); err != nil {
		return nil, err
	}
	if !reciprocal {
		return nil, tx.Commit(ctx)
	}

	var conversationID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO conversations (kind, direct_key, created_by_user_id)
		VALUES ('match', $1, $2)
		ON CONFLICT (direct_key) DO UPDATE SET kind = 'match', updated_at = NOW()
		RETURNING id
	`, low+":"+high, swiperID).Scan(&conversationID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO conversation_participants (conversation_id, user_id)
		VALUES ($1, $2), ($1, $3)
		ON CONFLICT (conversation_id, user_id) DO NOTHING
	`, conversationID, low, high); err != nil {
		return nil, err
	}

	result := &SwipeResult{ConversationID: conversationID}
	err = tx.QueryRow(ctx, `
		INSERT INTO matches (user_low_id, user_high_id, conversation_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_low_id, user_high_id) DO NOTHING
		RETURNING id, created_at
	`, low, high, conversationID).Scan(&result.MatchID, &result.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		// Already matched (cannot normally happen thanks to the lock).
		return nil, tx.Commit(ctx)
	}
	if err != nil {
		return nil, err
	}
	return result, tx.Commit(ctx)
}

func (r *PGRepository) ResetPasses(ctx context.Context, userID string) (int64, error) {
	tag, err := r.db.Exec(ctx, `DELETE FROM swipes WHERE swiper_id = $1 AND action = 'pass'`, userID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

const matchSelect = `
	SELECT m.id, m.conversation_id, m.created_at,
	       CASE WHEN m.user_low_id = $1 THEN m.user_high_id ELSE m.user_low_id END AS other_id,
	       lm.id, lm.sender_user_id, lm.content, lm.created_at,
	       (
	         SELECT COUNT(*) FROM (
	           SELECT 1 FROM messages um
	           WHERE um.conversation_id = m.conversation_id
	             AND um.sender_user_id <> $1
	             AND um.created_at > COALESCE(cp.last_read_at, '-infinity'::timestamptz)
	           LIMIT 100
	         ) capped
	       ) AS unread
	FROM matches m
	JOIN conversation_participants cp ON cp.conversation_id = m.conversation_id AND cp.user_id = $1
	LEFT JOIN LATERAL (
	  SELECT id, sender_user_id, content, created_at
	  FROM messages
	  WHERE conversation_id = m.conversation_id
	  ORDER BY created_at DESC, id DESC
	  LIMIT 1
	) lm ON TRUE
	WHERE (m.user_low_id = $1 OR m.user_high_id = $1)
`

func scanMatch(row pgx.Row) (storedMatch, error) {
	var m storedMatch
	var msgID, sender, content sql.NullString
	var msgAt sql.NullTime
	if err := row.Scan(&m.ID, &m.ConversationID, &m.CreatedAt, &m.OtherUserID, &msgID, &sender, &content, &msgAt, &m.UnreadCount); err != nil {
		return storedMatch{}, err
	}
	if msgID.Valid {
		m.LastMessage = &LastMessage{ID: msgID.String, SenderUserID: sender.String, Content: content.String, CreatedAt: msgAt.Time}
	}
	return m, nil
}

func (r *PGRepository) ListMatches(ctx context.Context, userID string, limit, offset int) ([]storedMatch, error) {
	rows, err := r.db.Query(ctx, matchSelect+`
		ORDER BY COALESCE(lm.created_at, m.created_at) DESC, m.id DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]storedMatch, 0, limit)
	for rows.Next() {
		m, err := scanMatch(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *PGRepository) GetMatch(ctx context.Context, userID, matchID string) (storedMatch, error) {
	m, err := scanMatch(r.db.QueryRow(ctx, matchSelect+` AND m.id = $2`, userID, matchID))
	if errors.Is(err, pgx.ErrNoRows) {
		return storedMatch{}, ErrRepoMatchNotFound
	}
	return m, err
}

// Unmatch deletes the conversation (cascading to the match, participants and
// messages) for both members. Swipes are kept so they do not reappear in
// each other's discovery.
func (r *PGRepository) Unmatch(ctx context.Context, userID, matchID string) (string, error) {
	var other string
	err := r.db.QueryRow(ctx, `
		WITH target AS (
			SELECT conversation_id,
			       CASE WHEN user_low_id = $1 THEN user_high_id ELSE user_low_id END AS other_id
			FROM matches
			WHERE id = $2 AND (user_low_id = $1 OR user_high_id = $1)
		)
		DELETE FROM conversations c
		USING target
		WHERE c.id = target.conversation_id
		RETURNING target.other_id
	`, userID, matchID).Scan(&other)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrRepoMatchNotFound
	}
	return other, err
}

func orderedPair(a, b string) (string, string) {
	if a < b {
		return a, b
	}
	return b, a
}
