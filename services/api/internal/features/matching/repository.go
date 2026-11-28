package matching

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrViewerNotFound = errors.New("viewer profile not found")
	ErrAlreadySwiped  = errors.New("profile already swiped")
	ErrMatchNotFound  = errors.New("match not found")
	ErrBlocked        = errors.New("users blocked each other")
)

// CandidateQuery describes the hard filters of a discovery lookup.
type CandidateQuery struct {
	Viewer        Viewer
	ViewerAge     int
	BornAfter     time.Time
	BornNotAfter  time.Time
	DeltaLat      float64
	DeltaLng      float64
	Limit         int
	TargetUserID  string // optional: restrict to a single profile
	ExcludeSwiped bool
}

type cardRow struct {
	UserID       string
	FirstName    string
	Birthdate    time.Time
	Gender       string
	Bio          string
	JobTitle     string
	City         string
	ShowDistance bool
	IsDemo       bool
	Latitude     float64
	Longitude    float64
}

type photoRow struct {
	UserID string
	ID     string
	Key    string
	Width  int
	Height int
}

type interestRow struct {
	UserID string
	ID     int
	Label  string
}

// CreatedMatch is returned when a like completes a mutual pair.
type CreatedMatch struct {
	MatchID        string
	ConversationID string
	CreatedAt      time.Time
}

type matchRow struct {
	MatchSummary
	OtherBirthdate time.Time
	PhotoKey       *string
}

type Repository interface {
	GetViewer(ctx context.Context, userID string) (Viewer, error)
	FindCandidates(ctx context.Context, q CandidateQuery) ([]Candidate, error)
	SharedInterestCounts(ctx context.Context, viewerID string, userIDs []string) (map[string]int, error)
	LoadCards(ctx context.Context, viewerID string, userIDs []string) ([]cardRow, []photoRow, []interestRow, map[int]bool, error)
	RecordSwipe(ctx context.Context, swiperID, targetID, action string) (*CreatedMatch, error)
	AreMatched(ctx context.Context, a, b string) (bool, error)
	IsBlockedEitherWay(ctx context.Context, a, b string) (bool, error)
	ListMatches(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) ([]matchRow, error)
	GetMatchSummary(ctx context.Context, userID, matchID string) (matchRow, error)
	DeleteMatch(ctx context.Context, userID, matchID string) (otherUserID string, err error)
	TouchLastActive(ctx context.Context, userID string) error
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

func (r *PGRepository) GetViewer(ctx context.Context, userID string) (Viewer, error) {
	var v Viewer
	var gender *string
	var birthdate *time.Time
	var lat, lng *float64
	err := r.dbPool.QueryRow(ctx, `
		SELECT p.user_id, p.gender, p.birthdate, p.latitude, p.longitude, p.is_complete,
		       pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km
		FROM profiles p JOIN preferences pr ON pr.user_id = p.user_id
		WHERE p.user_id = $1
	`, userID).Scan(&v.UserID, &gender, &birthdate, &lat, &lng, &v.IsComplete,
		&v.InterestedIn, &v.AgeMin, &v.AgeMax, &v.MaxDistanceKm)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Viewer{}, ErrViewerNotFound
		}
		return Viewer{}, err
	}
	if gender != nil {
		v.Gender = *gender
	}
	if birthdate != nil {
		v.Birthdate = *birthdate
	}
	if lat != nil && lng != nil {
		v.Latitude, v.Longitude = *lat, *lng
	}
	return v, nil
}

// FindCandidates applies every hard rule of discovery in a single indexed
// query: mutual gender and age preferences, mutual maximum distance, profile
// completeness/visibility/moderation, blocks in both directions and (by
// default) profiles already liked or passed.
func (r *PGRepository) FindCandidates(ctx context.Context, q CandidateQuery) ([]Candidate, error) {
	var target any
	if q.TargetUserID != "" {
		target = q.TargetUserID
	}
	v := q.Viewer
	rows, err := r.dbPool.Query(ctx, `
		SELECT c.user_id,
		       distance_km($7::float8, $8::float8, c.latitude, c.longitude) AS dist,
		       u.last_active_at,
		       EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = c.user_id AND s.target_id = $1 AND s.action = 'like') AS liked_viewer
		FROM profiles c
		JOIN preferences cp ON cp.user_id = c.user_id
		JOIN users u ON u.id = c.user_id
		WHERE c.is_complete AND NOT c.under_review AND cp.discoverable
		  AND c.user_id <> $1
		  AND ($13::uuid IS NULL OR c.user_id = $13::uuid)
		  AND c.gender = ANY($3::text[])
		  AND $2::text = ANY(cp.interested_in)
		  AND c.birthdate > $4::date AND c.birthdate <= $5::date
		  AND $6::int BETWEEN cp.age_min AND cp.age_max
		  AND c.latitude BETWEEN $7::float8 - $9::float8 AND $7::float8 + $9::float8
		  AND ($10::float8 >= 180 OR c.longitude BETWEEN $8::float8 - $10::float8 AND $8::float8 + $10::float8)
		  AND distance_km($7::float8, $8::float8, c.latitude, c.longitude) <= LEAST($11::int, cp.max_distance_km)
		  AND NOT EXISTS (
		    SELECT 1 FROM blocks b
		    WHERE (b.blocker_id = $1 AND b.blocked_id = c.user_id) OR (b.blocker_id = c.user_id AND b.blocked_id = $1)
		  )
		  AND (NOT $14::bool OR NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = $1 AND s.target_id = c.user_id))
		ORDER BY u.last_active_at DESC, c.user_id
		LIMIT $12::int
	`, v.UserID, v.Gender, v.InterestedIn, q.BornAfter, q.BornNotAfter, q.ViewerAge,
		v.Latitude, v.Longitude, q.DeltaLat, q.DeltaLng, v.MaxDistanceKm, q.Limit, target, q.ExcludeSwiped)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Candidate, error) {
		var c Candidate
		err := row.Scan(&c.UserID, &c.DistanceKm, &c.LastActiveAt, &c.LikedViewer)
		return c, err
	})
}

func (r *PGRepository) SharedInterestCounts(ctx context.Context, viewerID string, userIDs []string) (map[string]int, error) {
	counts := make(map[string]int, len(userIDs))
	if len(userIDs) == 0 {
		return counts, nil
	}
	rows, err := r.dbPool.Query(ctx, `
		SELECT ui.user_id, COUNT(*)
		FROM user_interests ui
		JOIN user_interests mine ON mine.interest_id = ui.interest_id AND mine.user_id = $1
		WHERE ui.user_id = ANY($2::uuid[])
		GROUP BY ui.user_id
	`, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		counts[id] = n
	}
	return counts, rows.Err()
}

// LoadCards fetches card data for several users with a constant number of
// queries (no N+1).
func (r *PGRepository) LoadCards(ctx context.Context, viewerID string, userIDs []string) ([]cardRow, []photoRow, []interestRow, map[int]bool, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.job_title, p.city,
		       pr.show_distance, u.is_demo, p.latitude, p.longitude
		FROM profiles p
		JOIN preferences pr ON pr.user_id = p.user_id
		JOIN users u ON u.id = p.user_id
		WHERE p.user_id = ANY($1::uuid[]) AND p.birthdate IS NOT NULL AND p.gender IS NOT NULL
	`, userIDs)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	cards, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (cardRow, error) {
		var c cardRow
		err := row.Scan(&c.UserID, &c.FirstName, &c.Birthdate, &c.Gender, &c.Bio, &c.JobTitle, &c.City,
			&c.ShowDistance, &c.IsDemo, &c.Latitude, &c.Longitude)
		return c, err
	})
	if err != nil {
		return nil, nil, nil, nil, err
	}

	rows, err = r.dbPool.Query(ctx, `
		SELECT user_id, id, storage_key, width, height FROM photos
		WHERE user_id = ANY($1::uuid[]) ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	photos, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (photoRow, error) {
		var p photoRow
		err := row.Scan(&p.UserID, &p.ID, &p.Key, &p.Width, &p.Height)
		return p, err
	})
	if err != nil {
		return nil, nil, nil, nil, err
	}

	rows, err = r.dbPool.Query(ctx, `
		SELECT ui.user_id, i.id, i.label FROM user_interests ui JOIN interests i ON i.id = ui.interest_id
		WHERE ui.user_id = ANY($1::uuid[]) ORDER BY i.label
	`, userIDs)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	interests, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (interestRow, error) {
		var i interestRow
		err := row.Scan(&i.UserID, &i.ID, &i.Label)
		return i, err
	})
	if err != nil {
		return nil, nil, nil, nil, err
	}

	rows, err = r.dbPool.Query(ctx, `SELECT interest_id FROM user_interests WHERE user_id = $1`, viewerID)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	mine, err := pgx.CollectRows(rows, pgx.RowTo[int16])
	if err != nil {
		return nil, nil, nil, nil, err
	}
	viewerInterests := make(map[int]bool, len(mine))
	for _, id := range mine {
		viewerInterests[int(id)] = true
	}
	return cards, photos, interests, viewerInterests, nil
}

func orderedPair(a, b string) (string, string) {
	if a < b {
		return a, b
	}
	return b, a
}

// RecordSwipe stores a like/pass and, when it completes a mutual like,
// atomically creates the match and its conversation. A transaction-scoped
// advisory lock on the pair serialises two people liking each other at the
// same instant, which would otherwise both miss the other's uncommitted like.
func (r *PGRepository) RecordSwipe(ctx context.Context, swiperID, targetID, action string) (*CreatedMatch, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	low, high := orderedPair(swiperID, targetID)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "pair:"+low+":"+high); err != nil {
		return nil, err
	}
	// Re-checked under the pair lock (blocks take the same lock).
	var blocked bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM blocks WHERE (blocker_id = $1 AND blocked_id = $2) OR (blocker_id = $2 AND blocked_id = $1))
	`, swiperID, targetID).Scan(&blocked); err != nil {
		return nil, err
	}
	if blocked {
		return nil, ErrBlocked
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, $3)
		ON CONFLICT (swiper_id, target_id) DO NOTHING
	`, swiperID, targetID, action)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrAlreadySwiped
	}

	if action != "like" {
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

	var m CreatedMatch
	err = tx.QueryRow(ctx, `
		INSERT INTO matches (user_a_id, user_b_id) VALUES ($1, $2)
		ON CONFLICT (user_a_id, user_b_id) DO NOTHING
		RETURNING id, created_at
	`, low, high).Scan(&m.MatchID, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Already matched (cannot normally happen thanks to the lock).
			return nil, tx.Commit(ctx)
		}
		return nil, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO conversations (match_id) VALUES ($1) RETURNING id`, m.MatchID).Scan(&m.ConversationID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO conversation_participants (conversation_id, user_id) VALUES ($1, $2), ($1, $3)
	`, m.ConversationID, low, high); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *PGRepository) AreMatched(ctx context.Context, a, b string) (bool, error) {
	low, high := orderedPair(a, b)
	var ok bool
	err := r.dbPool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM matches WHERE user_a_id = $1 AND user_b_id = $2)`, low, high).Scan(&ok)
	return ok, err
}

func (r *PGRepository) IsBlockedEitherWay(ctx context.Context, a, b string) (bool, error) {
	var blocked bool
	err := r.dbPool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM blocks
			WHERE (blocker_id = $1 AND blocked_id = $2) OR (blocker_id = $2 AND blocked_id = $1)
		)
	`, a, b).Scan(&blocked)
	return blocked, err
}

const matchSelect = `
	SELECT m.id, c.id, m.created_at,
	       other.id, op.first_name, op.birthdate, u.is_demo, ph.storage_key,
	       lm.body, lm.sender_id, lm.created_at,
	       (SELECT COUNT(*) FROM messages mm
	        WHERE mm.conversation_id = c.id AND mm.sender_id <> $1
	          AND mm.created_at > COALESCE(me.last_read_at, '-infinity'::timestamptz)) AS unread,
	       COALESCE(c.last_message_at, m.created_at) AS sort_at
	FROM matches m
	JOIN conversations c ON c.match_id = m.id
	JOIN conversation_participants me ON me.conversation_id = c.id AND me.user_id = $1
	CROSS JOIN LATERAL (SELECT CASE WHEN m.user_a_id = $1 THEN m.user_b_id ELSE m.user_a_id END AS id) other
	JOIN profiles op ON op.user_id = other.id
	JOIN users u ON u.id = other.id
	LEFT JOIN LATERAL (SELECT storage_key FROM photos WHERE user_id = other.id ORDER BY position LIMIT 1) ph ON TRUE
	LEFT JOIN LATERAL (
		SELECT body, sender_id, created_at FROM messages
		WHERE conversation_id = c.id ORDER BY created_at DESC, id DESC LIMIT 1
	) lm ON TRUE
`

func scanMatch(row pgx.CollectableRow) (matchRow, error) {
	var m matchRow
	var body, sender *string
	var sentAt *time.Time
	var birthdate *time.Time
	err := row.Scan(&m.MatchID, &m.ConversationID, &m.MatchedAt,
		&m.User.ID, &m.User.FirstName, &birthdate, &m.User.IsDemo, &m.PhotoKey,
		&body, &sender, &sentAt, &m.UnreadCount, &m.SortAt)
	if err != nil {
		return m, err
	}
	if birthdate != nil {
		m.OtherBirthdate = *birthdate
	}
	if body != nil && sender != nil && sentAt != nil {
		m.LastMessage = &MessagePreview{Body: *body, SenderID: *sender, CreatedAt: *sentAt}
	}
	return m, nil
}

// ListMatches returns matches ordered by latest activity, keyset-paginated.
// Conversations hidden by the user stay hidden until a new message arrives.
func (r *PGRepository) ListMatches(ctx context.Context, userID string, cursor *httpx.Cursor, limit int) ([]matchRow, error) {
	var at any
	var id any
	if cursor != nil {
		at, id = cursor.At, cursor.ID
	}
	rows, err := r.dbPool.Query(ctx, matchSelect+`
		WHERE (m.user_a_id = $1 OR m.user_b_id = $1)
		  AND (me.hidden_at IS NULL OR c.last_message_at > me.hidden_at)
		  AND ($2::timestamptz IS NULL OR (COALESCE(c.last_message_at, m.created_at), m.id) < ($2::timestamptz, $3::uuid))
		ORDER BY sort_at DESC, m.id DESC
		LIMIT $4
	`, userID, at, id, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanMatch)
}

func (r *PGRepository) GetMatchSummary(ctx context.Context, userID, matchID string) (matchRow, error) {
	rows, err := r.dbPool.Query(ctx, matchSelect+`
		WHERE (m.user_a_id = $1 OR m.user_b_id = $1) AND m.id = $2
	`, userID, matchID)
	if err != nil {
		return matchRow{}, err
	}
	list, err := pgx.CollectRows(rows, scanMatch)
	if err != nil {
		return matchRow{}, err
	}
	if len(list) == 0 {
		return matchRow{}, ErrMatchNotFound
	}
	return list[0], nil
}

// DeleteMatch removes a match the user belongs to (cascading to the
// conversation and its messages). The swipes are kept so the two profiles
// never reappear to each other.
func (r *PGRepository) DeleteMatch(ctx context.Context, userID, matchID string) (string, error) {
	var other string
	err := r.dbPool.QueryRow(ctx, `
		DELETE FROM matches WHERE id = $2 AND (user_a_id = $1 OR user_b_id = $1)
		RETURNING CASE WHEN user_a_id = $1 THEN user_b_id ELSE user_a_id END
	`, userID, matchID).Scan(&other)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrMatchNotFound
		}
		return "", err
	}
	return other, nil
}

func (r *PGRepository) TouchLastActive(ctx context.Context, userID string) error {
	_, err := r.dbPool.Exec(ctx, `
		UPDATE users SET last_active_at = NOW() WHERE id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}
