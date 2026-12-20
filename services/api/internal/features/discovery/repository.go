package discovery

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProfileIncomplete = errors.New("profile incomplete")
	ErrTargetUnavailable = errors.New("target unavailable")
	ErrAlreadySwiped     = errors.New("already swiped")
	ErrSelfSwipe         = errors.New("cannot swipe yourself")
)

type Repository interface {
	GetViewer(ctx context.Context, userID string) (Viewer, error)
	Feed(ctx context.Context, q FeedQuery) ([]candidateRow, error)
	GetProfileFor(ctx context.Context, viewer Viewer, targetID string) (candidateRow, error)
	LikesReceived(ctx context.Context, viewer Viewer, limit int, cursor *httpx.Cursor) ([]candidateRow, error)
	Swipe(ctx context.Context, swiperID, swiperName, targetID, action string) (SwipeOutcome, []notifications.Notification, error)
	TouchActivity(ctx context.Context, userID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) GetViewer(ctx context.Context, userID string) (Viewer, error) {
	v := Viewer{UserID: userID}
	var lat, lon *float64
	var interestedIn []string
	var minAge, maxAge, dist *int16
	err := r.db.QueryRow(ctx, `
		SELECT p.first_name, p.gender, p.birthdate, p.latitude::float8, p.longitude::float8,
		       (SELECT COUNT(*) FROM photos ph WHERE ph.user_id = p.user_id)::int,
		       pr.interested_in, pr.min_age, pr.max_age, pr.max_distance_km
		FROM profiles p
		LEFT JOIN preferences pr ON pr.user_id = p.user_id
		WHERE p.user_id = $1
	`, userID).Scan(&v.FirstName, &v.Gender, &v.Birthdate, &lat, &lon, &v.PhotoCount, &interestedIn, &minAge, &maxAge, &dist)
	if errors.Is(err, pgx.ErrNoRows) {
		return Viewer{}, ErrProfileIncomplete
	}
	if err != nil {
		return Viewer{}, err
	}
	v.Latitude, v.Longitude = lat, lon
	v.Prefs = profiles.DefaultPreferences()
	if interestedIn != nil {
		v.Prefs = profiles.Preferences{InterestedIn: interestedIn, MinAge: int(*minAge), MaxAge: int(*maxAge), MaxDistanceKm: int(*dist)}
	}
	return v, nil
}

// distanceExpr computes the great-circle distance (km) between the viewer
// ($lat, $lon) and the candidate, or NULL when either location is unknown.
const distanceExpr = `
	CASE WHEN %[1]s::float8 IS NULL OR p.latitude IS NULL THEN NULL ELSE
		6371.0 * 2 * asin(sqrt(
			power(sin(radians(p.latitude::float8 - %[1]s::float8) / 2), 2) +
			cos(radians(%[1]s::float8)) * cos(radians(p.latitude::float8)) *
			power(sin(radians(p.longitude::float8 - %[2]s::float8) / 2), 2)
		))
	END`

// visibleToBoth filters out blocked pairs in either direction.
const notBlocked = `
	NOT EXISTS (
		SELECT 1 FROM blocks b
		WHERE (b.blocker_id = $1 AND b.blocked_id = p.user_id)
		   OR (b.blocker_id = p.user_id AND b.blocked_id = $1)
	)`

const candidateColumns = `
	p.user_id, p.first_name, p.birthdate, p.gender, p.bio, p.city, p.job_title, p.height_cm, p.relationship_goal`

func (r *PGRepository) Feed(ctx context.Context, q FeedQuery) ([]candidateRow, error) {
	sql := `
		SELECT ` + candidateColumns + `, d.km,
		       EXISTS (SELECT 1 FROM swipes l WHERE l.swiper_id = p.user_id AND l.target_id = $1 AND l.action = 'like') AS liked_you
		FROM profiles p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN preferences pr ON pr.user_id = p.user_id
		CROSS JOIN LATERAL (SELECT ` + sprintf(distanceExpr, "$6", "$7") + ` AS km) d
		WHERE p.user_id <> $1
		  AND p.is_visible AND NOT p.under_review
		  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
		  -- the candidate matches the viewer's preferences
		  AND p.gender = ANY($2)
		  AND p.birthdate BETWEEN $3 AND $4
		  -- the viewer matches the candidate's preferences
		  AND $5 = ANY(COALESCE(pr.interested_in, ARRAY['woman', 'man', 'nonbinary']))
		  AND $8 BETWEEN COALESCE(pr.min_age, 18) AND COALESCE(pr.max_age, 99)
		  -- never show someone twice
		  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = $1 AND s.target_id = p.user_id)
		  AND ` + notBlocked + `
		  -- distance: when the viewer shares a location, candidates must too and
		  -- be within both people's maximum distance
		  AND ($6::float8 IS NULL OR (
		        p.latitude IS NOT NULL
		    AND p.latitude BETWEEN $9 AND $10
		    AND ($11::float8 IS NULL OR p.longitude BETWEEN $11 AND $12)
		    AND d.km <= LEAST($13, COALESCE(pr.max_distance_km, 50))
		  ))
		ORDER BY ` + rankingExpr + ` DESC, md5(p.user_id::text || $1::text || current_date::text)
		LIMIT $14`
	rows, err := r.db.Query(ctx, sql,
		q.Viewer.UserID, q.Viewer.Prefs.InterestedIn, q.Earliest, q.Latest, q.Viewer.Gender,
		q.Viewer.Latitude, q.Viewer.Longitude, q.ViewerAge,
		q.MinLat, q.MaxLat, q.MinLon, q.MaxLon, q.MaxDistance, q.Limit)
	if err != nil {
		return nil, err
	}
	out, err := collectCandidates(rows, false)
	if err != nil {
		return nil, err
	}
	return out, r.attachDetails(ctx, out)
}

func (r *PGRepository) GetProfileFor(ctx context.Context, viewer Viewer, targetID string) (candidateRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+candidateColumns+`, d.km,
		       EXISTS (SELECT 1 FROM swipes l WHERE l.swiper_id = p.user_id AND l.target_id = $1 AND l.action = 'like')
		FROM profiles p
		CROSS JOIN LATERAL (SELECT `+sprintf(distanceExpr, "$3", "$4")+` AS km) d
		WHERE p.user_id = $2 AND p.user_id <> $1
		  AND `+notBlocked+`
		  AND (
		    -- matched people can always see each other
		    EXISTS (SELECT 1 FROM matches m
		            WHERE m.user_low_id = LEAST($1::uuid, p.user_id) AND m.user_high_id = GREATEST($1::uuid, p.user_id))
		    OR (p.is_visible AND NOT p.under_review AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id))
		  )
	`, viewer.UserID, targetID, viewer.Latitude, viewer.Longitude)
	if err != nil {
		return candidateRow{}, err
	}
	out, err := collectCandidates(rows, false)
	if err != nil {
		return candidateRow{}, err
	}
	if len(out) == 0 {
		return candidateRow{}, ErrTargetUnavailable
	}
	if err := r.attachDetails(ctx, out); err != nil {
		return candidateRow{}, err
	}
	return out[0], nil
}

func (r *PGRepository) LikesReceived(ctx context.Context, viewer Viewer, limit int, cursor *httpx.Cursor) ([]candidateRow, error) {
	var curTime *time.Time
	var curID *string
	if cursor != nil {
		curTime, curID = &cursor.Time, &cursor.ID
	}
	rows, err := r.db.Query(ctx, `
		SELECT `+candidateColumns+`, d.km, TRUE, s.created_at
		FROM swipes s
		JOIN profiles p ON p.user_id = s.swiper_id
		CROSS JOIN LATERAL (SELECT `+sprintf(distanceExpr, "$2", "$3")+` AS km) d
		WHERE s.target_id = $1 AND s.action = 'like'
		  AND p.is_visible AND NOT p.under_review
		  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
		  AND NOT EXISTS (SELECT 1 FROM swipes mine WHERE mine.swiper_id = $1 AND mine.target_id = s.swiper_id)
		  AND `+notBlocked+`
		  AND ($4::timestamptz IS NULL OR (s.created_at, s.swiper_id) < ($4, $5::uuid))
		ORDER BY s.created_at DESC, s.swiper_id DESC
		LIMIT $6
	`, viewer.UserID, viewer.Latitude, viewer.Longitude, curTime, curID, limit)
	if err != nil {
		return nil, err
	}
	out, err := collectCandidates(rows, true)
	if err != nil {
		return nil, err
	}
	return out, r.attachDetails(ctx, out)
}

func collectCandidates(rows pgx.Rows, withSort bool) ([]candidateRow, error) {
	defer rows.Close()
	var out []candidateRow
	for rows.Next() {
		var c candidateRow
		var height *int16
		dest := []any{&c.UserID, &c.FirstName, &c.Birthdate, &c.Gender, &c.Bio, &c.City, &c.JobTitle, &height,
			&c.RelationshipGoal, &c.DistanceKm, &c.LikedYou}
		if withSort {
			dest = append(dest, &c.SortAt)
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		if height != nil {
			h := int(*height)
			c.HeightCm = &h
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// attachDetails loads interests and photos for all rows with two queries.
func (r *PGRepository) attachDetails(ctx context.Context, rows []candidateRow) error {
	if len(rows) == 0 {
		return nil
	}
	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = row.UserID
	}
	interests, err := profiles.ListUserInterests(ctx, r.db, ids)
	if err != nil {
		return err
	}
	photos, err := profiles.ListUserPhotos(ctx, r.db, ids)
	if err != nil {
		return err
	}
	for i := range rows {
		rows[i].Interests = interests[rows[i].UserID]
		rows[i].Photos = photos[rows[i].UserID]
	}
	return nil
}

// Swipe records a like or pass. When a like is mutual it creates exactly one
// match, its conversation and notifications, atomically. The pair is locked
// so two simultaneous likes cannot both miss each other.
func (r *PGRepository) Swipe(ctx context.Context, swiperID, swiperName, targetID, action string) (SwipeOutcome, []notifications.Notification, error) {
	low, high := swiperID, targetID
	if high < low {
		low, high = high, low
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return SwipeOutcome{}, nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('pair:' || $1::text || ':' || $2::text, 0))`, low, high); err != nil {
		return SwipeOutcome{}, nil, err
	}

	var targetName string
	err = tx.QueryRow(ctx, `
		SELECT p.first_name
		FROM profiles p
		WHERE p.user_id = $2
		  AND p.is_visible AND NOT p.under_review
		  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = p.user_id)
		  AND `+notBlocked+`
	`, swiperID, targetID).Scan(&targetName)
	if errors.Is(err, pgx.ErrNoRows) {
		return SwipeOutcome{}, nil, ErrTargetUnavailable
	}
	if err != nil {
		return SwipeOutcome{}, nil, err
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, $3)
		ON CONFLICT (swiper_id, target_id) DO NOTHING
	`, swiperID, targetID, action)
	if err != nil {
		if isForeignKeyViolation(err) {
			return SwipeOutcome{}, nil, ErrTargetUnavailable
		}
		return SwipeOutcome{}, nil, err
	}
	if tag.RowsAffected() == 0 {
		return SwipeOutcome{}, nil, ErrAlreadySwiped
	}

	var outcome SwipeOutcome
	var created []notifications.Notification
	if action != ActionLike {
		return outcome, nil, tx.Commit(ctx)
	}

	var mutual bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_id = $1 AND target_id = $2 AND action = 'like')
	`, targetID, swiperID).Scan(&mutual); err != nil {
		return SwipeOutcome{}, nil, err
	}

	if !mutual {
		n, err := notifications.Insert(ctx, tx, notifications.New{
			UserID: targetID,
			Type:   notifications.TypeLike,
			Title:  "Quelqu'un vous a liké",
			Body:   swiperName + " a aimé votre profil. Allez voir qui c'est !",
			Data:   map[string]string{"userId": swiperID},
		})
		if err != nil {
			return SwipeOutcome{}, nil, err
		}
		created = append(created, n)
		return outcome, created, tx.Commit(ctx)
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO matches (user_low_id, user_high_id) VALUES ($1, $2)
		ON CONFLICT (user_low_id, user_high_id) DO NOTHING
		RETURNING id
	`, low, high).Scan(&outcome.MatchID)
	if errors.Is(err, pgx.ErrNoRows) {
		// Already matched (cannot normally happen thanks to the pair lock).
		return SwipeOutcome{}, nil, ErrAlreadySwiped
	}
	if err != nil {
		return SwipeOutcome{}, nil, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO conversations (match_id) VALUES ($1) RETURNING id`, outcome.MatchID).Scan(&outcome.ConversationID); err != nil {
		return SwipeOutcome{}, nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO conversation_participants (conversation_id, user_id) VALUES ($1, $2), ($1, $3)
	`, outcome.ConversationID, swiperID, targetID); err != nil {
		return SwipeOutcome{}, nil, err
	}
	// The earlier "someone liked you" notification is superseded by the match.
	if _, err := tx.Exec(ctx, `
		DELETE FROM notifications WHERE user_id = $1 AND type = 'like' AND data->>'userId' = $2
	`, swiperID, targetID); err != nil {
		return SwipeOutcome{}, nil, err
	}
	for _, n := range []notifications.New{
		{UserID: swiperID, Type: notifications.TypeMatch, Title: "C'est un match !", Body: "Vous et " + targetName + " vous plaisez mutuellement.",
			Data: map[string]string{"conversationId": outcome.ConversationID, "userId": targetID}},
		{UserID: targetID, Type: notifications.TypeMatch, Title: "C'est un match !", Body: "Vous et " + swiperName + " vous plaisez mutuellement.",
			Data: map[string]string{"conversationId": outcome.ConversationID, "userId": swiperID}},
	} {
		created1, err := notifications.Insert(ctx, tx, n)
		if err != nil {
			return SwipeOutcome{}, nil, err
		}
		created = append(created, created1)
	}
	return outcome, created, tx.Commit(ctx)
}

func (r *PGRepository) TouchActivity(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET last_active_at = NOW() WHERE id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}

// isForeignKeyViolation reports a missing referenced row.
func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}
