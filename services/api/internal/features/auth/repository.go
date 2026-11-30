package auth

import (
	"context"
	"errors"
	"net"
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

type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (User, error)
	GetUserByEmail(ctx context.Context, email string) (storedUser, error)
	GetUserByID(ctx context.Context, userID string) (storedUser, error)
	CreateSession(ctx context.Context, userID, tokenHash, userAgent, ip string, expiresAt time.Time) (storedSession, error)
	RotateSession(ctx context.Context, oldHash, newHash, userAgent, ip string, expiresAt time.Time) (storedSession, error)
	RevokeSessionByTokenHash(ctx context.Context, tokenHash string) (userID string, err error)
	RevokeAllSessions(ctx context.Context, userID string) error
	SessionActive(ctx context.Context, userID, sessionID string) (bool, error)
	CreateResetCode(ctx context.Context, userID, codeHash string, expiresAt time.Time) error
	ConsumeResetCodeAndSetPassword(ctx context.Context, userID, codeHash, passwordHash string) error
	DeleteUser(ctx context.Context, userID string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

const userColumns = `
	u.id, u.email, u.password_hash, u.created_at,
	EXISTS (SELECT 1 FROM profiles p WHERE p.user_id = u.id)
	  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = u.id)`

func scanUser(row pgx.Row) (storedUser, error) {
	var u storedUser
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.OnboardingComplete)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedUser{}, errRepoNotFound
	}
	return u, err
}

func (r *PGRepository) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
	var u User
	err := r.db.QueryRow(ctx, `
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

func (r *PGRepository) GetUserByEmail(ctx context.Context, email string) (storedUser, error) {
	return scanUser(r.db.QueryRow(ctx, `SELECT`+userColumns+` FROM users u WHERE u.email = $1`, email))
}

func (r *PGRepository) GetUserByID(ctx context.Context, userID string) (storedUser, error) {
	return scanUser(r.db.QueryRow(ctx, `SELECT`+userColumns+` FROM users u WHERE u.id = $1`, userID))
}

func (r *PGRepository) CreateSession(ctx context.Context, userID, tokenHash, userAgent, ip string, expiresAt time.Time) (storedSession, error) {
	var s storedSession
	err := r.db.QueryRow(ctx, `
		WITH touched AS (UPDATE users SET last_active_at = NOW() WHERE id = $1)
		INSERT INTO sessions (user_id, token_hash, user_agent, ip_address, expires_at, last_used_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, user_id
	`, userID, tokenHash, nullable(truncate(userAgent, 255)), nullableIP(ip), expiresAt).Scan(&s.ID, &s.UserID)
	return s, err
}

// RotateSession atomically swaps the refresh token hash. Using the old hash in
// the WHERE clause means a refresh token can only ever be used once.
func (r *PGRepository) RotateSession(ctx context.Context, oldHash, newHash, userAgent, ip string, expiresAt time.Time) (storedSession, error) {
	var s storedSession
	err := r.db.QueryRow(ctx, `
		UPDATE sessions
		SET token_hash = $2,
		    user_agent = COALESCE($3, user_agent),
		    ip_address = COALESCE($4, ip_address),
		    expires_at = $5,
		    last_used_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()
		RETURNING id, user_id
	`, oldHash, newHash, nullable(truncate(userAgent, 255)), nullableIP(ip), expiresAt).Scan(&s.ID, &s.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedSession{}, errRepoNotFound
	}
	if err == nil {
		_, err = r.db.Exec(ctx, `UPDATE users SET last_active_at = NOW() WHERE id = $1`, s.UserID)
	}
	return s, err
}

func (r *PGRepository) RevokeSessionByTokenHash(ctx context.Context, tokenHash string) (string, error) {
	var userID string
	err := r.db.QueryRow(ctx, `
		UPDATE sessions SET revoked_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL
		RETURNING user_id
	`, tokenHash).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return userID, err
}

func (r *PGRepository) RevokeAllSessions(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
	return err
}

func (r *PGRepository) SessionActive(ctx context.Context, userID, sessionID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM sessions
			WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL AND expires_at > NOW()
		)
	`, sessionID, userID).Scan(&ok)
	return ok, err
}

func (r *PGRepository) CreateResetCode(ctx context.Context, userID, codeHash string, expiresAt time.Time) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	// Only the most recent code is valid.
	if _, err := tx.Exec(ctx, `UPDATE password_reset_codes SET used_at = NOW() WHERE user_id = $1 AND used_at IS NULL`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO password_reset_codes (user_id, code_hash, expires_at) VALUES ($1, $2, $3)`, userID, codeHash, expiresAt); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) ConsumeResetCodeAndSetPassword(ctx context.Context, userID, codeHash, passwordHash string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	tag, err := tx.Exec(ctx, `
		UPDATE password_reset_codes SET used_at = NOW()
		WHERE user_id = $1 AND code_hash = $2 AND used_at IS NULL AND expires_at > NOW()
	`, userID, codeHash)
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

// DeleteUser removes the account; foreign keys cascade to every table holding
// personal data (profile, photos, swipes, matches, messages, notifications...).
func (r *PGRepository) DeleteUser(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	return err
}

func truncate(v string, max int) string {
	if len(v) > max {
		return v[:max]
	}
	return v
}

func nullable(v string) any {
	if v == "" {
		return nil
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
