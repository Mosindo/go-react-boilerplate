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

type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (User, error)
	GetUserByEmail(ctx context.Context, email string) (storedUser, error)
	GetUserByID(ctx context.Context, userID string) (storedUser, error)
	CreateSession(ctx context.Context, userID, tokenHash, userAgent, ip string, expiresAt time.Time) (storedSession, error)
	RotateSession(ctx context.Context, tokenHash, nextHash, userAgent, ip string, expiresAt time.Time) (storedSession, error)
	RevokeSession(ctx context.Context, tokenHash string) (string, error)
	RevokeReusedSession(ctx context.Context, tokenHash string) (string, error)
	CreateResetCode(ctx context.Context, userID, codeHash string, expiresAt time.Time) error
	ActiveResetCode(ctx context.Context, userID string) (storedResetCode, error)
	ConsumeResetAttempt(ctx context.Context, codeID string, max int) (bool, error)
	ResetPassword(ctx context.Context, userID, codeID, passwordHash string) error
	DeleteUser(ctx context.Context, userID string) (deletedAccount, error)
}

type PGRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) *PGRepository {
	return &PGRepository{pool: pool}
}

func (r *PGRepository) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
	var u User
	err := r.pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash) VALUES ($1, $2)
		RETURNING id, email, created_at
	`, email, passwordHash).Scan(&u.ID, &u.Email, &u.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return User{}, errRepoEmailExists
		}
		return User{}, err
	}
	return u, nil
}

func (r *PGRepository) getUser(ctx context.Context, where string, arg string) (storedUser, error) {
	var s storedUser
	err := r.pool.QueryRow(ctx, `SELECT id, email, created_at, password_hash FROM users WHERE `+where, arg).
		Scan(&s.User.ID, &s.User.Email, &s.User.CreatedAt, &s.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedUser{}, errRepoNotFound
	}
	return s, err
}

func (r *PGRepository) GetUserByEmail(ctx context.Context, email string) (storedUser, error) {
	return r.getUser(ctx, "email = $1", email)
}

func (r *PGRepository) GetUserByID(ctx context.Context, userID string) (storedUser, error) {
	return r.getUser(ctx, "id = $1", userID)
}

func (r *PGRepository) CreateSession(ctx context.Context, userID, tokenHash, userAgent, ip string, expiresAt time.Time) (storedSession, error) {
	var s storedSession
	err := r.pool.QueryRow(ctx, `
		INSERT INTO sessions (user_id, token_hash, user_agent, ip_address, expires_at, last_used_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, user_id
	`, userID, tokenHash, nullable(truncate(userAgent, 256)), nullableIP(ip), expiresAt).Scan(&s.ID, &s.UserID)
	return s, err
}

// RotateSession swaps the refresh token hash atomically: a refresh token can
// be used exactly once.
func (r *PGRepository) RotateSession(ctx context.Context, tokenHash, nextHash, userAgent, ip string, expiresAt time.Time) (storedSession, error) {
	var s storedSession
	err := r.pool.QueryRow(ctx, `
		UPDATE sessions
		SET previous_token_hash = token_hash,
		    token_hash = $2,
		    user_agent = COALESCE($3, user_agent),
		    ip_address = COALESCE($4, ip_address),
		    expires_at = $5,
		    last_used_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()
		RETURNING id, user_id
	`, tokenHash, nextHash, nullable(truncate(userAgent, 256)), nullableIP(ip), expiresAt).Scan(&s.ID, &s.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedSession{}, errRepoNotFound
	}
	return s, err
}

func (r *PGRepository) RevokeSession(ctx context.Context, tokenHash string) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		UPDATE sessions SET revoked_at = NOW() WHERE token_hash = $1 AND revoked_at IS NULL RETURNING id
	`, tokenHash).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// RevokeReusedSession revokes the active session whose previous refresh
// token is being replayed.
func (r *PGRepository) RevokeReusedSession(ctx context.Context, tokenHash string) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		UPDATE sessions SET revoked_at = NOW()
		WHERE previous_token_hash = $1 AND revoked_at IS NULL RETURNING id
	`, tokenHash).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return id, err
}

func (r *PGRepository) CreateResetCode(ctx context.Context, userID, codeHash string, expiresAt time.Time) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// Only the latest code is valid.
	if _, err := tx.Exec(ctx, `
		UPDATE password_reset_codes SET used_at = NOW() WHERE user_id = $1 AND used_at IS NULL
	`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO password_reset_codes (user_id, code_hash, expires_at) VALUES ($1, $2, $3)
	`, userID, codeHash, expiresAt); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) ActiveResetCode(ctx context.Context, userID string) (storedResetCode, error) {
	var c storedResetCode
	err := r.pool.QueryRow(ctx, `
		SELECT id, code_hash, attempts FROM password_reset_codes
		WHERE user_id = $1 AND used_at IS NULL AND expires_at > NOW()
		ORDER BY created_at DESC LIMIT 1
	`, userID).Scan(&c.ID, &c.CodeHash, &c.Attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedResetCode{}, errRepoNotFound
	}
	return c, err
}

func (r *PGRepository) ConsumeResetAttempt(ctx context.Context, codeID string, max int) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE password_reset_codes SET attempts = attempts + 1 WHERE id = $1 AND attempts < $2
	`, codeID, max)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// ResetPassword sets the new hash, consumes the code and revokes every
// session so a stolen session cannot survive a recovery.
func (r *PGRepository) ResetPassword(ctx context.Context, userID, codeID, passwordHash string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		UPDATE password_reset_codes SET used_at = NOW() WHERE id = $1 AND used_at IS NULL
	`, codeID)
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

// DeleteUser removes the account; every personal row cascades (profile,
// photos, swipes, matches, messages, blocks, notifications, sessions).
// Reports filed by or against the account are kept anonymised for moderation.
func (r *PGRepository) DeleteUser(ctx context.Context, userID string) (deletedAccount, error) {
	var out deletedAccount
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return out, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rows, err := tx.Query(ctx, `SELECT storage_key FROM photos WHERE user_id = $1`, userID)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			rows.Close()
			return out, err
		}
		out.PhotoKeys = append(out.PhotoKeys, k)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, err
	}
	rows, err = tx.Query(ctx, `
		SELECT id, CASE WHEN user_a_id = $1 THEN user_b_id ELSE user_a_id END
		FROM matches WHERE user_a_id = $1 OR user_b_id = $1
	`, userID)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var m removedMatch
		if err := rows.Scan(&m.ID, &m.OtherID); err != nil {
			rows.Close()
			return out, err
		}
		out.Matches = append(out.Matches, m)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, err
	}
	tag, err := tx.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	if err != nil {
		return out, err
	}
	if tag.RowsAffected() == 0 {
		return out, errRepoNotFound
	}
	return out, tx.Commit(ctx)
}

func nullable(v string) any {
	if v == "" {
		return nil
	}
	return v
}

// truncate returns valid UTF-8 of at most n runes.
func truncate(v string, n int) string {
	v = strings.ToValidUTF8(v, "")
	runes := []rune(v)
	if len(runes) > n {
		return string(runes[:n])
	}
	return v
}

func nullableIP(v string) any {
	ip := net.ParseIP(v)
	if ip == nil {
		return nil
	}
	return ip.String()
}
