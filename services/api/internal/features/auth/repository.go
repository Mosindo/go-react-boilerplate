package auth

import (
	"context"
	"errors"
	"net"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errRepoEmailExists = errors.New("email exists")
	errRepoNotFound    = errors.New("not found")
)

type storedUser struct {
	User
	PasswordHash string
}

type storedSession struct {
	ID     string
	UserID string
}

type storedReset struct {
	ID       string
	UserID   string
	CodeHash string
	Attempts int
}

type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (User, error)
	GetUserByEmail(ctx context.Context, email string) (storedUser, error)
	GetUserByID(ctx context.Context, userID string) (storedUser, error)
	UpdatePasswordHash(ctx context.Context, userID, passwordHash string) error
	DeleteUser(ctx context.Context, userID string) (photoKeys []string, err error)

	CreateSession(ctx context.Context, userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time) (storedSession, error)
	GetActiveSessionByTokenHash(ctx context.Context, tokenHash string) (storedSession, error)
	RotateSessionToken(ctx context.Context, sessionID, currentTokenHash, nextTokenHash, userAgent, ipAddress string, expiresAt time.Time) error
	RevokeSessionByTokenHash(ctx context.Context, tokenHash string) (storedSession, error)
	RevokeUserSessions(ctx context.Context, userID, exceptSessionID string) error

	CreatePasswordReset(ctx context.Context, userID, codeHash string, expiresAt time.Time) error
	GetActivePasswordReset(ctx context.Context, userID string) (storedReset, error)
	ConsumeResetAttempt(ctx context.Context, resetID string, maxAttempts int) (bool, error)
	ConsumePasswordReset(ctx context.Context, resetID, userID, passwordHash string) error
}

type PGRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) *PGRepository {
	return &PGRepository{pool: pool}
}

func (r *PGRepository) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
	var user User
	err := r.pool.QueryRow(ctx, `
		WITH created AS (
			INSERT INTO users (email, password_hash)
			VALUES ($1, $2)
			RETURNING id, email, created_at
		), prefs AS (
			INSERT INTO preferences (user_id) SELECT id FROM created
		)
		SELECT id, email, created_at FROM created
	`, email, passwordHash).Scan(&user.ID, &user.Email, &user.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return User{}, errRepoEmailExists
		}
		return User{}, err
	}
	return user, nil
}

func (r *PGRepository) GetUserByEmail(ctx context.Context, email string) (storedUser, error) {
	return r.getUser(ctx, `WHERE email = $1`, email)
}

func (r *PGRepository) GetUserByID(ctx context.Context, userID string) (storedUser, error) {
	return r.getUser(ctx, `WHERE id = $1`, userID)
}

func (r *PGRepository) getUser(ctx context.Context, where string, arg string) (storedUser, error) {
	var user storedUser
	err := r.pool.QueryRow(ctx, `SELECT id, email, password_hash, created_at FROM users `+where, arg).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedUser{}, errRepoNotFound
	}
	return user, err
}

func (r *PGRepository) UpdatePasswordHash(ctx context.Context, userID, passwordHash string) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, passwordHash)
	return err
}

// DeleteUser removes the account and, through ON DELETE CASCADE, every row tied to it
// (profile, preferences, photos, swipes, matches, messages, blocks, notifications, sessions).
// It returns the storage keys of the deleted photos so the caller can remove the files.
func (r *PGRepository) DeleteUser(ctx context.Context, userID string) ([]string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `SELECT storage_key FROM photos WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}

	// Other members' notifications that name this member (e.g. "new match with …").
	if _, err := tx.Exec(ctx, `DELETE FROM notifications WHERE data->>'userId' = $1::text`, userID); err != nil {
		return nil, err
	}
	tag, err := tx.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, errRepoNotFound
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return keys, nil
}

func (r *PGRepository) CreateSession(ctx context.Context, userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time) (storedSession, error) {
	var session storedSession
	err := r.pool.QueryRow(ctx, `
		INSERT INTO sessions (user_id, token_hash, user_agent, ip_address, expires_at, last_used_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, user_id
	`, userID, tokenHash, nullableString(userAgent), nullableIP(ipAddress), expiresAt).Scan(&session.ID, &session.UserID)
	if err != nil {
		return storedSession{}, err
	}
	_, _ = r.pool.Exec(ctx, `UPDATE users SET last_active_at = NOW() WHERE id = $1`, userID)
	return session, nil
}

func (r *PGRepository) GetActiveSessionByTokenHash(ctx context.Context, tokenHash string) (storedSession, error) {
	var session storedSession
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id
		FROM sessions
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()
	`, tokenHash).Scan(&session.ID, &session.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedSession{}, errRepoNotFound
	}
	return session, err
}

// RotateSessionToken swaps the refresh token atomically: the WHERE on the current hash makes a
// replayed (already rotated) refresh token fail.
func (r *PGRepository) RotateSessionToken(ctx context.Context, sessionID, currentTokenHash, nextTokenHash, userAgent, ipAddress string, expiresAt time.Time) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE sessions
		SET token_hash = $3,
		    user_agent = COALESCE($4, user_agent),
		    ip_address = COALESCE($5, ip_address),
		    expires_at = $6,
		    last_used_at = NOW()
		WHERE id = $1 AND token_hash = $2 AND revoked_at IS NULL AND expires_at > NOW()
	`, sessionID, currentTokenHash, nextTokenHash, nullableString(userAgent), nullableIP(ipAddress), expiresAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errRepoNotFound
	}
	return nil
}

func (r *PGRepository) RevokeSessionByTokenHash(ctx context.Context, tokenHash string) (storedSession, error) {
	var session storedSession
	err := r.pool.QueryRow(ctx, `
		UPDATE sessions SET revoked_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL
		RETURNING id, user_id
	`, tokenHash).Scan(&session.ID, &session.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedSession{}, errRepoNotFound
	}
	return session, err
}

func (r *PGRepository) RevokeUserSessions(ctx context.Context, userID, exceptSessionID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE sessions SET revoked_at = NOW()
		WHERE user_id = $1 AND revoked_at IS NULL AND ($2 = '' OR id::text <> $2)
	`, userID, exceptSessionID)
	return err
}

func (r *PGRepository) CreatePasswordReset(ctx context.Context, userID, codeHash string, expiresAt time.Time) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Only the latest code is valid.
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

func (r *PGRepository) GetActivePasswordReset(ctx context.Context, userID string) (storedReset, error) {
	var reset storedReset
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, code_hash, attempts
		FROM password_resets
		WHERE user_id = $1 AND used_at IS NULL AND expires_at > NOW()
		ORDER BY created_at DESC
		LIMIT 1
	`, userID).Scan(&reset.ID, &reset.UserID, &reset.CodeHash, &reset.Attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedReset{}, errRepoNotFound
	}
	return reset, err
}

// ConsumeResetAttempt atomically spends one attempt; it fails once the budget is exhausted,
// so concurrent guesses cannot exceed maxAttempts.
func (r *PGRepository) ConsumeResetAttempt(ctx context.Context, resetID string, maxAttempts int) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE password_resets SET attempts = attempts + 1
		WHERE id = $1 AND attempts < $2 AND used_at IS NULL
	`, resetID, maxAttempts)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// ConsumePasswordReset marks the code used, sets the new password and revokes every session.
func (r *PGRepository) ConsumePasswordReset(ctx context.Context, resetID, userID, passwordHash string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `UPDATE password_resets SET used_at = NOW() WHERE id = $1 AND used_at IS NULL`, resetID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errRepoNotFound
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, passwordHash); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	value = strings.ToValidUTF8(value, "")
	if runes := []rune(value); len(runes) > 256 {
		value = string(runes[:256])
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
