package matching

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProfileIncomplete = errors.New("complete your profile before liking")
	ErrTargetUnavailable = errors.New("profile unavailable")
	ErrSelfAction        = errors.New("you cannot like yourself")
	ErrMatchNotFound     = errors.New("match not found")
)

type Repository interface {
	Readiness(ctx context.Context, userID string) (Readiness, int, error)
	CandidatePool(ctx context.Context, userID string, poolSize int) ([]Candidate, error)
	Decide(ctx context.Context, likerID, likedID, action string) (DecisionResult, error)
	LikesReceived(ctx context.Context, userID string, limit, offset int) ([]string, error)
	ListMatches(ctx context.Context, userID string, limit, offset int) ([]MatchRow, error)
	GetMatchByID(ctx context.Context, userID, matchID string) (MatchRow, error)
	DeleteMatch(ctx context.Context, userID, matchID string) (MatchRow, error)
	Relationship(ctx context.Context, viewerID, targetID string) (Relationship, error)
}

// Relationship summarises what a viewer may see of a target profile.
type Relationship struct {
	TargetVisible bool
	MatchID       *string
	LikedMe       bool
	MyDecision    *string
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

func orderedPair(a, b string) (string, string) {
	if a < b {
		return a, b
	}
	return b, a
}

func pairKey(a, b string) string {
	lo, hi := orderedPair(a, b)
	return lo + ":" + hi
}

func (r *PGRepository) Readiness(ctx context.Context, userID string) (Readiness, int, error) {
	var rd Readiness
	var maxDistance *int
	err := r.dbPool.QueryRow(ctx, `
		SELECT
			EXISTS (SELECT 1 FROM profiles WHERE user_id = $1),
			EXISTS (SELECT 1 FROM preferences WHERE user_id = $1),
			EXISTS (SELECT 1 FROM photos WHERE user_id = $1),
			EXISTS (SELECT 1 FROM profiles WHERE user_id = $1 AND latitude IS NOT NULL),
			(SELECT max_distance_km FROM preferences WHERE user_id = $1)
	`, userID).Scan(&rd.HasProfile, &rd.HasPreferences, &rd.HasPhoto, &rd.HasLocation, &maxDistance)
	if err != nil {
		return Readiness{}, 0, err
	}
	if maxDistance == nil {
		return rd, 0, nil
	}
	return rd, *maxDistance, nil
}

// CandidatePool returns profiles compatible with the viewer, in both
// directions (gender interest, age range, distance), excluding profiles the
// viewer already liked/passed, blocked users (either way), hidden profiles
// and profiles without a photo. Ranking happens in the service.
func (r *PGRepository) CandidatePool(ctx context.Context, userID string, poolSize int) ([]Candidate, error) {
	rows, err := r.dbPool.Query(ctx, `
		WITH me AS (
			SELECT p.user_id, p.gender, p.birthdate, p.latitude, p.longitude,
			       pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km
			FROM profiles p
			JOIN preferences pr ON pr.user_id = p.user_id
			WHERE p.user_id = $1 AND p.latitude IS NOT NULL
		)
		SELECT c.user_id, c.distance, c.last_active_at, c.shared, c.liked_me
		FROM me
		CROSS JOIN LATERAL (
			SELECT p.user_id,
			       distance_km(me.latitude, me.longitude, p.latitude, p.longitude) AS distance,
			       p.last_active_at,
			       (SELECT COUNT(*)
			          FROM user_interests a
			          JOIN user_interests b ON b.interest_id = a.interest_id AND b.user_id = me.user_id
			         WHERE a.user_id = p.user_id)::int AS shared,
			       EXISTS (SELECT 1 FROM likes l
			                WHERE l.liker_user_id = p.user_id AND l.liked_user_id = me.user_id AND l.action = 'like') AS liked_me,
			       pr.max_distance_km AS their_max
			FROM profiles p
			JOIN preferences pr ON pr.user_id = p.user_id
			WHERE p.user_id <> me.user_id
			  AND p.discoverable
			  AND p.latitude BETWEEN me.latitude - me.max_distance_km / 111.0 AND me.latitude + me.max_distance_km / 111.0
			  AND p.gender = ANY (me.interested_in)
			  AND me.gender = ANY (pr.interested_in)
			  AND p.birthdate <= (CURRENT_DATE - make_interval(years => me.age_min))::date
			  AND p.birthdate >  (CURRENT_DATE - make_interval(years => me.age_max + 1))::date
			  AND me.birthdate <= (CURRENT_DATE - make_interval(years => pr.age_min))::date
			  AND me.birthdate >  (CURRENT_DATE - make_interval(years => pr.age_max + 1))::date
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
			  AND NOT EXISTS (SELECT 1 FROM likes l WHERE l.liker_user_id = me.user_id AND l.liked_user_id = p.user_id)
			  AND NOT EXISTS (
			        SELECT 1 FROM blocks b
			         WHERE (b.blocker_user_id = me.user_id AND b.blocked_user_id = p.user_id)
			            OR (b.blocker_user_id = p.user_id AND b.blocked_user_id = me.user_id))
		) c
		WHERE c.distance <= me.max_distance_km
		  AND c.distance <= c.their_max
		ORDER BY c.last_active_at DESC, c.user_id
		LIMIT $2
	`, userID, poolSize)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Candidate, 0, poolSize)
	for rows.Next() {
		var c Candidate
		if err := rows.Scan(&c.UserID, &c.DistanceKm, &c.LastActiveAt, &c.SharedInterests, &c.LikedViewer); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

// Decide records a like/pass and creates the match when the like is mutual.
// A transaction-scoped advisory lock on the (unordered) pair makes two
// simultaneous mutual likes produce exactly one match.
func (r *PGRepository) Decide(ctx context.Context, likerID, likedID, action string) (DecisionResult, error) {
	if likerID == likedID {
		return DecisionResult{}, ErrSelfAction
	}
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return DecisionResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	key := pairKey(likerID, likedID)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('pair:' || $1, 0))`, key); err != nil {
		return DecisionResult{}, err
	}

	var likerOK, targetOK, blocked bool
	if err := tx.QueryRow(ctx, `
		SELECT
			EXISTS (SELECT 1 FROM profiles WHERE user_id = $1)
			  AND EXISTS (SELECT 1 FROM photos WHERE user_id = $1),
			EXISTS (
				SELECT 1 FROM profiles p
				WHERE p.user_id = $2
				  AND EXISTS (SELECT 1 FROM photos WHERE user_id = $2)
				  AND (p.discoverable OR EXISTS (
				        SELECT 1 FROM likes WHERE liker_user_id = $2 AND liked_user_id = $1 AND action = 'like'))
			),
			EXISTS (
				SELECT 1 FROM blocks
				WHERE (blocker_user_id = $1 AND blocked_user_id = $2)
				   OR (blocker_user_id = $2 AND blocked_user_id = $1)
			)
	`, likerID, likedID).Scan(&likerOK, &targetOK, &blocked); err != nil {
		return DecisionResult{}, err
	}
	if !likerOK {
		return DecisionResult{}, ErrProfileIncomplete
	}
	if !targetOK || blocked {
		return DecisionResult{}, ErrTargetUnavailable
	}

	result := DecisionResult{Action: action}
	var inserted string
	err = tx.QueryRow(ctx, `
		INSERT INTO likes (liker_user_id, liked_user_id, action)
		VALUES ($1, $2, $3)
		ON CONFLICT (liker_user_id, liked_user_id) DO NOTHING
		RETURNING action
	`, likerID, likedID, action).Scan(&inserted)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		// Already decided: idempotent answer with the original decision.
		result.AlreadyDecided = true
		if err := tx.QueryRow(ctx, `
			SELECT action FROM likes WHERE liker_user_id = $1 AND liked_user_id = $2
		`, likerID, likedID).Scan(&result.Action); err != nil {
			return DecisionResult{}, err
		}
		match, err := matchBetween(ctx, tx, likerID, likedID)
		if err != nil {
			return DecisionResult{}, err
		}
		result.Match = match
		return result, tx.Commit(ctx)
	case err != nil:
		return DecisionResult{}, err
	}

	if action != ActionLike {
		return result, tx.Commit(ctx)
	}

	var reciprocal bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM likes WHERE liker_user_id = $1 AND liked_user_id = $2 AND action = 'like')
	`, likedID, likerID).Scan(&reciprocal); err != nil {
		return DecisionResult{}, err
	}
	if !reciprocal {
		return result, tx.Commit(ctx)
	}

	var conversationID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO conversations (kind, direct_key, created_by_user_id)
		VALUES ('match', 'match:' || $1, $2)
		ON CONFLICT (direct_key) DO UPDATE SET updated_at = NOW()
		RETURNING id
	`, key, likerID).Scan(&conversationID); err != nil {
		return DecisionResult{}, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO conversation_participants (conversation_id, user_id)
		VALUES ($1, $2), ($1, $3)
		ON CONFLICT (conversation_id, user_id) DO NOTHING
	`, conversationID, likerID, likedID); err != nil {
		return DecisionResult{}, err
	}
	lo, hi := orderedPair(likerID, likedID)
	if _, err := tx.Exec(ctx, `
		INSERT INTO matches (user_a_id, user_b_id, conversation_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_a_id, user_b_id) DO NOTHING
	`, lo, hi, conversationID); err != nil {
		return DecisionResult{}, err
	}
	match, err := matchBetween(ctx, tx, likerID, likedID)
	if err != nil {
		return DecisionResult{}, err
	}
	result.Match = match
	return result, tx.Commit(ctx)
}

func matchBetween(ctx context.Context, tx pgx.Tx, userID, peerID string) (*MatchRow, error) {
	lo, hi := orderedPair(userID, peerID)
	var m MatchRow
	err := tx.QueryRow(ctx, `
		SELECT id, conversation_id, created_at FROM matches WHERE user_a_id = $1 AND user_b_id = $2
	`, lo, hi).Scan(&m.ID, &m.ConversationID, &m.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	m.PeerID = peerID
	return &m, nil
}

// LikesReceived lists people who liked the viewer and are still awaiting the
// viewer's decision. Free for everyone: no paywall on "who liked me".
func (r *PGRepository) LikesReceived(ctx context.Context, userID string, limit, offset int) ([]string, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT l.liker_user_id
		FROM likes l
		WHERE l.liked_user_id = $1
		  AND l.action = 'like'
		  AND NOT EXISTS (SELECT 1 FROM likes mine WHERE mine.liker_user_id = $1 AND mine.liked_user_id = l.liker_user_id)
		  AND NOT EXISTS (
		        SELECT 1 FROM blocks b
		         WHERE (b.blocker_user_id = $1 AND b.blocked_user_id = l.liker_user_id)
		            OR (b.blocker_user_id = l.liker_user_id AND b.blocked_user_id = $1))
		  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = l.liker_user_id)
		ORDER BY l.created_at DESC, l.liker_user_id
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]string, 0, limit)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

const matchSelect = `
	SELECT m.id, m.conversation_id, m.created_at,
	       CASE WHEN m.user_a_id = $1 THEN m.user_b_id ELSE m.user_a_id END AS peer_id,
	       lm.content, lm.sender_user_id, lm.created_at,
	       (SELECT COUNT(*) FROM messages um
	         WHERE um.conversation_id = m.conversation_id
	           AND um.sender_user_id <> $1
	           AND um.created_at > COALESCE(cp.last_read_at, '-infinity'::timestamptz))::int,
	       peer_cp.last_read_at
	FROM matches m
	JOIN conversation_participants cp
	  ON cp.conversation_id = m.conversation_id AND cp.user_id = $1
	LEFT JOIN conversation_participants peer_cp
	  ON peer_cp.conversation_id = m.conversation_id AND peer_cp.user_id <> $1
	LEFT JOIN LATERAL (
		SELECT content, sender_user_id, created_at
		FROM messages
		WHERE conversation_id = m.conversation_id
		ORDER BY created_at DESC, id DESC
		LIMIT 1
	) lm ON TRUE
	WHERE NOT EXISTS (
	        SELECT 1 FROM blocks b
	         WHERE (b.blocker_user_id = m.user_a_id AND b.blocked_user_id = m.user_b_id)
	            OR (b.blocker_user_id = m.user_b_id AND b.blocked_user_id = m.user_a_id))
`

func scanMatches(rows pgx.Rows) ([]MatchRow, error) {
	defer rows.Close()
	items := make([]MatchRow, 0)
	for rows.Next() {
		var m MatchRow
		var content, senderID *string
		var sentAt *time.Time
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.CreatedAt, &m.PeerID, &content, &senderID, &sentAt, &m.UnreadCount, &m.PeerLastReadAt); err != nil {
			return nil, err
		}
		if content != nil && senderID != nil && sentAt != nil {
			m.LastMessage = &LastMessage{Content: *content, SenderID: *senderID, CreatedAt: *sentAt}
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

// ListMatches returns the viewer's matches, most recent activity first, with
// the last message and unread count (bounded work per page row).
func (r *PGRepository) ListMatches(ctx context.Context, userID string, limit, offset int) ([]MatchRow, error) {
	rows, err := r.dbPool.Query(ctx, matchSelect+`
		  AND (m.user_a_id = $1 OR m.user_b_id = $1)
		ORDER BY COALESCE(lm.created_at, m.created_at) DESC, m.id DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return scanMatches(rows)
}

func (r *PGRepository) GetMatchByID(ctx context.Context, userID, matchID string) (MatchRow, error) {
	rows, err := r.dbPool.Query(ctx, matchSelect+`
		  AND m.id = $2 AND (m.user_a_id = $1 OR m.user_b_id = $1)
	`, userID, matchID)
	if err != nil {
		return MatchRow{}, err
	}
	items, err := scanMatches(rows)
	if err != nil {
		return MatchRow{}, err
	}
	if len(items) == 0 {
		return MatchRow{}, ErrMatchNotFound
	}
	return items[0], nil
}

// DeleteMatch (unmatch) removes the conversation, which cascades to the match,
// its messages and participants. Likes are kept so the pair never reappears
// in discovery.
func (r *PGRepository) DeleteMatch(ctx context.Context, userID, matchID string) (MatchRow, error) {
	var m MatchRow
	err := r.dbPool.QueryRow(ctx, `
		WITH target AS (
			SELECT id, conversation_id, created_at,
			       CASE WHEN user_a_id = $1 THEN user_b_id ELSE user_a_id END AS peer_id
			FROM matches
			WHERE id = $2 AND (user_a_id = $1 OR user_b_id = $1)
		), deleted AS (
			DELETE FROM conversations c USING target t WHERE c.id = t.conversation_id
		)
		SELECT id, conversation_id, created_at, peer_id FROM target
	`, userID, matchID).Scan(&m.ID, &m.ConversationID, &m.CreatedAt, &m.PeerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return MatchRow{}, ErrMatchNotFound
	}
	return m, err
}

func (r *PGRepository) Relationship(ctx context.Context, viewerID, targetID string) (Relationship, error) {
	var rel Relationship
	var existsUnblocked bool
	var discoverable *bool
	lo, hi := orderedPair(viewerID, targetID)
	err := r.dbPool.QueryRow(ctx, `
		SELECT
			EXISTS (
				SELECT 1 FROM profiles p
				WHERE p.user_id = $2
				  AND EXISTS (SELECT 1 FROM photos WHERE user_id = $2)
				  AND NOT EXISTS (
				        SELECT 1 FROM blocks b
				         WHERE (b.blocker_user_id = $1 AND b.blocked_user_id = $2)
				            OR (b.blocker_user_id = $2 AND b.blocked_user_id = $1))
			) AS exists_unblocked,
			(SELECT discoverable FROM profiles WHERE user_id = $2),
			(SELECT id::text FROM matches WHERE user_a_id = $3 AND user_b_id = $4),
			EXISTS (SELECT 1 FROM likes WHERE liker_user_id = $2 AND liked_user_id = $1 AND action = 'like'),
			(SELECT action FROM likes WHERE liker_user_id = $1 AND liked_user_id = $2)
	`, viewerID, targetID, lo, hi).Scan(&existsUnblocked, &discoverable, &rel.MatchID, &rel.LikedMe, &rel.MyDecision)
	if err != nil {
		return Relationship{}, err
	}
	// Hidden (paused) profiles stay visible to people they matched or liked.
	rel.TargetVisible = existsUnblocked && viewerID != targetID &&
		((discoverable != nil && *discoverable) || rel.MatchID != nil || rel.LikedMe)
	return rel, nil
}
