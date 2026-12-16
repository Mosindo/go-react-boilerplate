package matching

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/features/profiles"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrTargetUnavailable = errors.New("profile unavailable")
	ErrProfileIncomplete = errors.New("complete your profile (with at least one photo) first")
	ErrCannotSwipeSelf   = errors.New("cannot swipe yourself")
	ErrMatchNotFound     = errors.New("match not found")
)

type SwipeOutcome struct {
	Inserted     bool
	Direction    string
	MatchID      string
	MatchCreated bool
}

type Repository interface {
	Swipe(ctx context.Context, swiperID, targetID, direction string) (SwipeOutcome, error)
	ListMatches(ctx context.Context, userID string, limit, offset int) ([]storedMatch, error)
	GetMatch(ctx context.Context, userID, matchID string) (storedMatch, error)
	DeleteMatch(ctx context.Context, userID, matchID string) (partnerID string, err error)
	ResetPasses(ctx context.Context, userID string) (int64, error)
	PartnerIDs(ctx context.Context, userID string) ([]string, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// Swipe records a like/pass and creates the match when the like is mutual.
// A transaction-scoped advisory lock on the (unordered) pair serialises two
// users liking each other at the same instant, so the match is never missed
// nor duplicated (the unique pair constraint is the final safety net).
func (r *PGRepository) Swipe(ctx context.Context, swiperID, targetID, direction string) (SwipeOutcome, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return SwipeOutcome{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(LEAST($1::text, $2::text) || ':' || GREATEST($1::text, $2::text), 0))`, swiperID, targetID); err != nil {
		return SwipeOutcome{}, err
	}

	var swiperComplete, targetAvailable bool
	err = tx.QueryRow(ctx, `
		SELECT
			EXISTS (SELECT 1 FROM profiles p WHERE p.user_id = $1)
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = $1),
			EXISTS (SELECT 1 FROM profiles t WHERE t.user_id = $2 AND t.discoverable)
			  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = $2)
			  AND NOT `+profiles.BlockedEitherWaySQL("$1::uuid", "$2::uuid")+`
	`, swiperID, targetID).Scan(&swiperComplete, &targetAvailable)
	if err != nil {
		return SwipeOutcome{}, err
	}
	if !swiperComplete {
		return SwipeOutcome{}, ErrProfileIncomplete
	}
	if !targetAvailable {
		return SwipeOutcome{}, ErrTargetUnavailable
	}

	out := SwipeOutcome{Direction: direction}
	err = tx.QueryRow(ctx, `
		INSERT INTO swipes (swiper_id, target_id, direction)
		VALUES ($1, $2, $3)
		ON CONFLICT (swiper_id, target_id) DO NOTHING
		RETURNING TRUE
	`, swiperID, targetID, direction).Scan(&out.Inserted)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return SwipeOutcome{}, err
	}

	if !out.Inserted {
		// Repeated swipe: idempotent, report the existing state.
		if err := tx.QueryRow(ctx, `SELECT direction FROM swipes WHERE swiper_id = $1 AND target_id = $2`, swiperID, targetID).Scan(&out.Direction); err != nil {
			return SwipeOutcome{}, err
		}
		err := tx.QueryRow(ctx, `
			SELECT id FROM matches WHERE user_a_id = LEAST($1::uuid, $2::uuid) AND user_b_id = GREATEST($1::uuid, $2::uuid)
		`, swiperID, targetID).Scan(&out.MatchID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return SwipeOutcome{}, err
		}
		return out, tx.Commit(ctx)
	}

	if direction == ActionLike {
		var reciprocal bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM swipes WHERE swiper_id = $2 AND target_id = $1 AND direction = 'like')
		`, swiperID, targetID).Scan(&reciprocal); err != nil {
			return SwipeOutcome{}, err
		}
		if reciprocal {
			err := tx.QueryRow(ctx, `
				INSERT INTO matches (user_a_id, user_b_id)
				VALUES (LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid))
				ON CONFLICT (user_a_id, user_b_id) DO NOTHING
				RETURNING id
			`, swiperID, targetID).Scan(&out.MatchID)
			switch {
			case err == nil:
				out.MatchCreated = true
			case errors.Is(err, pgx.ErrNoRows):
			default:
				return SwipeOutcome{}, err
			}
		}
	}
	return out, tx.Commit(ctx)
}

const matchSelect = `
	SELECT m.id, m.created_at, m.last_activity_at,
	       p.user_id, p.first_name, p.birthdate,
	       ph.id, ph.position, ph.width, ph.height,
	       lm.id, lm.body, lm.sender_id, lm.created_at, lm.read_at,
	       (SELECT COUNT(*) FROM messages um WHERE um.match_id = m.id AND um.recipient_id = $1 AND um.read_at IS NULL)::int
	FROM matches m
	JOIN profiles p ON p.user_id = CASE WHEN m.user_a_id = $1 THEN m.user_b_id ELSE m.user_a_id END
	LEFT JOIN LATERAL (
		SELECT id, position, width, height FROM photos WHERE user_id = p.user_id ORDER BY position LIMIT 1
	) ph ON TRUE
	LEFT JOIN LATERAL (
		SELECT id, body, sender_id, created_at, read_at FROM messages
		WHERE match_id = m.id ORDER BY created_at DESC, id DESC LIMIT 1
	) lm ON TRUE
	WHERE (m.user_a_id = $1 OR m.user_b_id = $1)`

func scanMatch(row pgx.Row) (storedMatch, error) {
	var m storedMatch
	var photoID, msgID, msgBody, msgSender *string
	var photoPos, photoW, photoH *int
	var msgCreated *time.Time
	var msg MessagePreview
	err := row.Scan(&m.ID, &m.CreatedAt, &m.LastActivityAt, &m.PartnerID, &m.FirstName, &m.Birthdate,
		&photoID, &photoPos, &photoW, &photoH,
		&msgID, &msgBody, &msgSender, &msgCreated, &msg.ReadAt, &m.UnreadCount)
	if err != nil {
		return storedMatch{}, err
	}
	if photoID != nil {
		m.Photo = &profiles.StoredPhoto{ID: *photoID, Position: *photoPos, Width: *photoW, Height: *photoH}
	}
	if msgID != nil {
		msg.ID, msg.Body, msg.SenderID, msg.CreatedAt = *msgID, *msgBody, *msgSender, *msgCreated
		m.LastMessage = &msg
	}
	return m, nil
}

func (r *PGRepository) ListMatches(ctx context.Context, userID string, limit, offset int) ([]storedMatch, error) {
	rows, err := r.db.Query(ctx, matchSelect+`
		ORDER BY m.last_activity_at DESC, m.id DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (storedMatch, error) { return scanMatch(row) })
}

func (r *PGRepository) GetMatch(ctx context.Context, userID, matchID string) (storedMatch, error) {
	m, err := scanMatch(r.db.QueryRow(ctx, matchSelect+` AND m.id = $2`, userID, matchID))
	if errors.Is(err, pgx.ErrNoRows) {
		return storedMatch{}, ErrMatchNotFound
	}
	return m, err
}

// DeleteMatch removes a match (and its messages) if the user belongs to it.
func (r *PGRepository) DeleteMatch(ctx context.Context, userID, matchID string) (string, error) {
	var partnerID string
	err := r.db.QueryRow(ctx, `
		DELETE FROM matches
		WHERE id = $2 AND (user_a_id = $1 OR user_b_id = $1)
		RETURNING CASE WHEN user_a_id = $1 THEN user_b_id ELSE user_a_id END
	`, userID, matchID).Scan(&partnerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrMatchNotFound
	}
	return partnerID, err
}

func (r *PGRepository) ResetPasses(ctx context.Context, userID string) (int64, error) {
	tag, err := r.db.Exec(ctx, `DELETE FROM swipes WHERE swiper_id = $1 AND direction = 'pass'`, userID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (r *PGRepository) PartnerIDs(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.db.Query(ctx, `
		SELECT CASE WHEN user_a_id = $1 THEN user_b_id ELSE user_a_id END::text
		FROM matches WHERE user_a_id = $1 OR user_b_id = $1
	`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
