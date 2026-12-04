package auth

import (
	"context"
	"errors"
	"net"
	"strings"
	"time"

	"example.com/api/internal/platform/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRepositoryEmailExists = errors.New("auth email already exists")
	ErrRepositoryNotFound    = errors.New("auth user not found")
	ErrRepositorySessionGone = errors.New("auth session not found")
)

type StoredUserWithPassword struct {
	User         User
	PasswordHash string
	Status       string
}

type StoredSession struct {
	ID     string
	UserID string
}

type StoredReset struct {
	ID       string
	CodeHash string
	Attempts int
}

// AccountFootprint lists what must be cleaned outside the database when an
// account is deleted.
type AccountFootprint struct {
	PhotoKeys []string
	PeerIDs   []string
}

type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (User, error)
	GetUserAuthByEmail(ctx context.Context, email string) (StoredUserWithPassword, error)
	GetUserAuthByID(ctx context.Context, userID string) (StoredUserWithPassword, error)
	GetUserByID(ctx context.Context, userID string) (User, error)
	CreateSession(ctx context.Context, userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error)
	GetActiveSessionByTokenHash(ctx context.Context, tokenHash string) (StoredSession, error)
	RotateSessionToken(ctx context.Context, sessionID, currentTokenHash, nextTokenHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error)
	RevokeSessionByTokenHash(ctx context.Context, tokenHash string) (userID string, err error)
	ValidateSession(ctx context.Context, userID, sessionID string) error
	RecentResetExists(ctx context.Context, userID string, since time.Time) (bool, error)
	CreatePasswordReset(ctx context.Context, userID, codeHash string, expiresAt time.Time) error
	ReserveResetAttempt(ctx context.Context, userID string, maxAttempts int) (StoredReset, error)
	CompletePasswordReset(ctx context.Context, userID, resetID, passwordHash string) error
	AccountFootprint(ctx context.Context, userID string) (AccountFootprint, error)
	DeleteUser(ctx context.Context, userID string) error
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

// profileCompleteSQL: a profile is usable once it has a profile row, at least
// one photo and a location.
const userSelectSQL = `
	SELECT u.id, u.email, u.is_demo, u.created_at,
	       EXISTS (
	         SELECT 1 FROM profiles p
	         WHERE p.user_id = u.id
	           AND p.latitude IS NOT NULL
	           AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = u.id)
	       ) AS profile_complete
	FROM users u
`

func scanUser(row pgx.Row, extra ...any) (User, error) {
	var user User
	dest := append([]any{&user.ID, &user.Email, &user.IsDemo, &user.CreatedAt, &user.ProfileComplete}, extra...)
	err := row.Scan(dest...)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrRepositoryNotFound
	}
	return user, err
}

func (r *PGRepository) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
	var user User
	err := r.dbPool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id, email, is_demo, created_at
	`, email, passwordHash).Scan(&user.ID, &user.Email, &user.IsDemo, &user.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return User{}, ErrRepositoryEmailExists
		}
		return User{}, err
	}
	return user, nil
}

func (r *PGRepository) GetUserAuthByEmail(ctx context.Context, email string) (StoredUserWithPassword, error) {
	return r.getUserAuth(ctx, "u.email = $1", email)
}

func (r *PGRepository) GetUserAuthByID(ctx context.Context, userID string) (StoredUserWithPassword, error) {
	return r.getUserAuth(ctx, "u.id = $1", userID)
}

func (r *PGRepository) getUserAuth(ctx context.Context, where string, arg string) (StoredUserWithPassword, error) {
	var stored StoredUserWithPassword
	row := r.dbPool.QueryRow(ctx, `
		SELECT q.id, q.email, q.is_demo, q.created_at, q.profile_complete, u.password_hash, u.status
		FROM (`+userSelectSQL+` WHERE `+where+`) q
		JOIN users u ON u.id = q.id
	`, arg)
	user, err := scanUser(row, &stored.PasswordHash, &stored.Status)
	if err != nil {
		return StoredUserWithPassword{}, err
	}
	stored.User = user
	return stored, nil
}

func (r *PGRepository) GetUserByID(ctx context.Context, userID string) (User, error) {
	return scanUser(r.dbPool.QueryRow(ctx, userSelectSQL+` WHERE u.id = $1`, userID))
}

func (r *PGRepository) CreateSession(ctx context.Context, userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error) {
	var session StoredSession
	err := r.dbPool.QueryRow(ctx, `
		INSERT INTO sessions (user_id, token_hash, user_agent, ip_address, expires_at, last_used_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, user_id
	`, userID, tokenHash, truncate(userAgent, 300), nullableIP(ipAddress), expiresAt).Scan(&session.ID, &session.UserID)
	return session, err
}

func (r *PGRepository) GetActiveSessionByTokenHash(ctx context.Context, tokenHash string) (StoredSession, error) {
	var session StoredSession
	err := r.dbPool.QueryRow(ctx, `
		SELECT s.id, s.user_id
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1
		  AND s.revoked_at IS NULL
		  AND s.expires_at > NOW()
		  AND u.status <> 'suspended'
	`, tokenHash).Scan(&session.ID, &session.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredSession{}, ErrRepositorySessionGone
	}
	return session, err
}

// RotateSessionToken only succeeds for the presented token: two concurrent
// refreshes with the same token cannot both obtain a new one.
func (r *PGRepository) RotateSessionToken(ctx context.Context, sessionID, currentTokenHash, nextTokenHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error) {
	var session StoredSession
	err := r.dbPool.QueryRow(ctx, `
		UPDATE sessions
		SET token_hash = $2,
		    user_agent = COALESCE($3, user_agent),
		    ip_address = COALESCE($4, ip_address),
		    expires_at = $5,
		    last_used_at = NOW()
		WHERE id = $1
		  AND token_hash = $6
		  AND revoked_at IS NULL
		RETURNING id, user_id
	`, sessionID, nextTokenHash, truncate(userAgent, 300), nullableIP(ipAddress), expiresAt, currentTokenHash).Scan(&session.ID, &session.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredSession{}, ErrRepositorySessionGone
	}
	return session, err
}

func (r *PGRepository) RevokeSessionByTokenHash(ctx context.Context, tokenHash string) (string, error) {
	var userID string
	err := r.dbPool.QueryRow(ctx, `
		UPDATE sessions SET revoked_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL
		RETURNING user_id
	`, tokenHash).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrRepositorySessionGone
	}
	return userID, err
}

// ValidateSession is called on every authenticated request. It also refreshes
// last_active_at at most every 5 minutes (used by the discovery ranking).
func (r *PGRepository) ValidateSession(ctx context.Context, userID, sessionID string) error {
	var status string
	err := r.dbPool.QueryRow(ctx, `
		WITH touch AS (
			UPDATE users SET last_active_at = NOW()
			WHERE id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
		)
		SELECT u.status
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.id = $2
		  AND s.user_id = $1
		  AND s.revoked_at IS NULL
		  AND s.expires_at > NOW()
	`, userID, sessionID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.ErrSessionInactive
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" { // malformed uuid in a forged token
			return middleware.ErrSessionInactive
		}
		return err
	}
	if status == "suspended" {
		return middleware.ErrAccountSuspended
	}
	return nil
}

func (r *PGRepository) RecentResetExists(ctx context.Context, userID string, since time.Time) (bool, error) {
	var exists bool
	err := r.dbPool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM password_resets WHERE user_id = $1 AND created_at > $2)
	`, userID, since).Scan(&exists)
	return exists, err
}

// CreatePasswordReset invalidates previous codes so only the latest works.
func (r *PGRepository) CreatePasswordReset(ctx context.Context, userID, codeHash string, expiresAt time.Time) error {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `UPDATE password_resets SET used_at = NOW() WHERE user_id = $1 AND used_at IS NULL`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO password_resets (user_id, code_hash, expires_at) VALUES ($1, $2, $3)
	`, userID, codeHash, expiresAt); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ReserveResetAttempt atomically consumes one attempt on the latest active
// code and returns it, or ErrRepositoryNotFound when none is left.
func (r *PGRepository) ReserveResetAttempt(ctx context.Context, userID string, maxAttempts int) (StoredReset, error) {
	var reset StoredReset
	err := r.dbPool.QueryRow(ctx, `
		UPDATE password_resets SET attempts = attempts + 1
		WHERE id = (
			SELECT id FROM password_resets
			WHERE user_id = $1 AND used_at IS NULL AND expires_at > NOW()
			ORDER BY created_at DESC
			LIMIT 1
		)
		AND attempts < $2
		RETURNING id, code_hash, attempts
	`, userID, maxAttempts).Scan(&reset.ID, &reset.CodeHash, &reset.Attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredReset{}, ErrRepositoryNotFound
	}
	return reset, err
}

// CompletePasswordReset updates the hash, consumes the code and revokes every
// existing session in one transaction.
func (r *PGRepository) CompletePasswordReset(ctx context.Context, userID, resetID, passwordHash string) error {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `UPDATE password_resets SET used_at = NOW() WHERE id = $1 AND used_at IS NULL`, resetID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRepositoryNotFound
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, passwordHash); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) AccountFootprint(ctx context.Context, userID string) (AccountFootprint, error) {
	footprint := AccountFootprint{PhotoKeys: []string{}, PeerIDs: []string{}}
	rows, err := r.dbPool.Query(ctx, `SELECT storage_key FROM photos WHERE user_id = $1`, userID)
	if err != nil {
		return footprint, err
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return footprint, err
	}
	footprint.PhotoKeys = keys

	rows, err = r.dbPool.Query(ctx, `
		SELECT CASE WHEN user_low_id = $1 THEN user_high_id ELSE user_low_id END
		FROM matches
		WHERE (user_low_id = $1 OR user_high_id = $1) AND unmatched_at IS NULL
	`, userID)
	if err != nil {
		return footprint, err
	}
	peers, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return footprint, err
	}
	footprint.PeerIDs = peers
	return footprint, nil
}

// DeleteUser removes the account; foreign keys cascade to every personal row
// (profile, photos, swipes, matches, conversations, messages, notifications).
// Reports keep their row with the user reference nulled for moderation.
func (r *PGRepository) DeleteUser(ctx context.Context, userID string) error {
	tag, err := r.dbPool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRepositoryNotFound
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func truncate(value string, max int) any {
	if value == "" {
		return nil
	}
	if len(value) > max {
		return strings.ToValidUTF8(value[:max], "")
	}
	return value
}

func nullableIP(value string) any {
	ip := net.ParseIP(value)
	if ip == nil {
		return nil
	}
	return ip.String()
}
