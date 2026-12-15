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
	ErrRepositoryEmailExists = errors.New("auth email already exists")
	ErrRepositoryNotFound    = errors.New("auth user not found")
	ErrRepositorySessionGone = errors.New("auth session not found")
)

type StoredUserWithPassword struct {
	User         User
	PasswordHash string
}

type StoredSession struct {
	ID     string
	UserID string
}

type StoredResetToken struct {
	ID       string
	CodeHash string
	Attempts int
}

// DeletedAccount lists side effects to apply outside the database after an
// account is removed.
type DeletedAccount struct {
	StorageKeys []string
	MatchPeers  []MatchPeer
}

type MatchPeer struct {
	MatchID string
	UserID  string
}

type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (User, error)
	GetUserAuthByEmail(ctx context.Context, email string) (StoredUserWithPassword, error)
	GetUserAuthByID(ctx context.Context, userID string) (StoredUserWithPassword, error)
	GetUserByID(ctx context.Context, userID string) (User, error)
	CreateSession(ctx context.Context, userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error)
	GetActiveSessionByTokenHash(ctx context.Context, tokenHash string) (StoredSession, error)
	RotateSessionToken(ctx context.Context, sessionID, currentTokenHash, nextTokenHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error)
	RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error
	ValidateSession(ctx context.Context, userID, sessionID string) (bool, error)
	CreateResetToken(ctx context.Context, userID, codeHash string, expiresAt time.Time) error
	GetActiveResetToken(ctx context.Context, userID string) (StoredResetToken, error)
	IncrementResetAttempts(ctx context.Context, tokenID string, maxAttempts int) error
	CompletePasswordReset(ctx context.Context, userID, tokenID, passwordHash string) error
	DeleteUser(ctx context.Context, userID string) (DeletedAccount, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
	var u User
	err := r.db.QueryRow(ctx, `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id, email, is_demo, created_at
	`, email, passwordHash).Scan(&u.ID, &u.Email, &u.IsDemo, &u.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return User{}, ErrRepositoryEmailExists
		}
		return User{}, err
	}
	return u, nil
}

func (r *PGRepository) getUserAuth(ctx context.Context, where string, arg string) (StoredUserWithPassword, error) {
	var u StoredUserWithPassword
	err := r.db.QueryRow(ctx, `
		SELECT id, email, is_demo, created_at, password_hash
		FROM users
		WHERE `+where+` = $1
	`, arg).Scan(&u.User.ID, &u.User.Email, &u.User.IsDemo, &u.User.CreatedAt, &u.PasswordHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StoredUserWithPassword{}, ErrRepositoryNotFound
		}
		return StoredUserWithPassword{}, err
	}
	return u, nil
}

func (r *PGRepository) GetUserAuthByEmail(ctx context.Context, email string) (StoredUserWithPassword, error) {
	return r.getUserAuth(ctx, "email", email)
}

func (r *PGRepository) GetUserAuthByID(ctx context.Context, userID string) (StoredUserWithPassword, error) {
	return r.getUserAuth(ctx, "id", userID)
}

func (r *PGRepository) GetUserByID(ctx context.Context, userID string) (User, error) {
	stored, err := r.GetUserAuthByID(ctx, userID)
	if err != nil {
		return User{}, err
	}
	return stored.User, nil
}

func (r *PGRepository) CreateSession(ctx context.Context, userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error) {
	var s StoredSession
	err := r.db.QueryRow(ctx, `
		INSERT INTO sessions (user_id, token_hash, user_agent, ip_address, expires_at, last_used_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, user_id
	`, userID, tokenHash, nullableString(truncate(userAgent, 256)), nullableIP(ipAddress), expiresAt).Scan(&s.ID, &s.UserID)
	return s, err
}

func (r *PGRepository) GetActiveSessionByTokenHash(ctx context.Context, tokenHash string) (StoredSession, error) {
	var s StoredSession
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id
		FROM sessions
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()
	`, tokenHash).Scan(&s.ID, &s.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StoredSession{}, ErrRepositorySessionGone
		}
		return StoredSession{}, err
	}
	return s, nil
}

// RotateSessionToken swaps the refresh token atomically. Matching on the
// current hash makes concurrent refreshes with the same token race-safe: only
// one of them wins.
func (r *PGRepository) RotateSessionToken(ctx context.Context, sessionID, currentTokenHash, nextTokenHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error) {
	var s StoredSession
	err := r.db.QueryRow(ctx, `
		UPDATE sessions
		SET token_hash = $3,
		    user_agent = COALESCE($4, user_agent),
		    ip_address = COALESCE($5, ip_address),
		    expires_at = $6,
		    last_used_at = NOW()
		WHERE id = $1 AND token_hash = $2 AND revoked_at IS NULL AND expires_at > NOW()
		RETURNING id, user_id
	`, sessionID, currentTokenHash, nextTokenHash, nullableString(truncate(userAgent, 256)), nullableIP(ipAddress), expiresAt).Scan(&s.ID, &s.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StoredSession{}, ErrRepositorySessionGone
		}
		return StoredSession{}, err
	}
	return s, nil
}

func (r *PGRepository) RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE sessions SET revoked_at = NOW(), last_used_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL
	`, tokenHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRepositorySessionGone
	}
	return nil
}

// ValidateSession reports whether the session is active and, at most every
// few minutes, refreshes users.last_active_at (used to rank discovery).
func (r *PGRepository) ValidateSession(ctx context.Context, userID, sessionID string) (bool, error) {
	var active bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM sessions
			WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL AND expires_at > NOW()
		)
	`, sessionID, userID).Scan(&active)
	if err != nil {
		return false, err
	}
	if active {
		_, err = r.db.Exec(ctx, `
			UPDATE users SET last_active_at = NOW()
			WHERE id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
		`, userID)
		if err != nil {
			return false, err
		}
	}
	return active, nil
}

func (r *PGRepository) CreateResetToken(ctx context.Context, userID, codeHash string, expiresAt time.Time) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// Only the latest code is valid.
	if _, err := tx.Exec(ctx, `
		UPDATE password_reset_tokens SET used_at = NOW()
		WHERE user_id = $1 AND used_at IS NULL
	`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO password_reset_tokens (user_id, code_hash, expires_at)
		VALUES ($1, $2, $3)
	`, userID, codeHash, expiresAt); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) GetActiveResetToken(ctx context.Context, userID string) (StoredResetToken, error) {
	var t StoredResetToken
	err := r.db.QueryRow(ctx, `
		SELECT id, code_hash, attempts
		FROM password_reset_tokens
		WHERE user_id = $1 AND used_at IS NULL AND expires_at > NOW()
		ORDER BY created_at DESC
		LIMIT 1
	`, userID).Scan(&t.ID, &t.CodeHash, &t.Attempts)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StoredResetToken{}, ErrRepositoryNotFound
		}
		return StoredResetToken{}, err
	}
	return t, nil
}

func (r *PGRepository) IncrementResetAttempts(ctx context.Context, tokenID string, maxAttempts int) error {
	_, err := r.db.Exec(ctx, `
		UPDATE password_reset_tokens
		SET attempts = attempts + 1,
		    used_at = CASE WHEN attempts + 1 >= $2 THEN NOW() ELSE used_at END
		WHERE id = $1
	`, tokenID, maxAttempts)
	return err
}

func (r *PGRepository) CompletePasswordReset(ctx context.Context, userID, tokenID, passwordHash string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE password_reset_tokens SET used_at = NOW()
		WHERE id = $1 AND user_id = $2 AND used_at IS NULL
	`, tokenID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRepositoryNotFound
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, passwordHash); err != nil {
		return err
	}
	// Sign out every device.
	if _, err := tx.Exec(ctx, `UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// DeleteUser removes the account. Every user-owned row cascades through
// foreign keys; reports filed by the user are kept anonymized (SET NULL).
func (r *PGRepository) DeleteUser(ctx context.Context, userID string) (DeletedAccount, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DeletedAccount{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var out DeletedAccount
	rows, err := tx.Query(ctx, `SELECT storage_key FROM photos WHERE user_id = $1`, userID)
	if err != nil {
		return DeletedAccount{}, err
	}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			rows.Close()
			return DeletedAccount{}, err
		}
		out.StorageKeys = append(out.StorageKeys, key)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return DeletedAccount{}, err
	}

	rows, err = tx.Query(ctx, `
		SELECT id, CASE WHEN user_a_id = $1 THEN user_b_id ELSE user_a_id END
		FROM matches
		WHERE user_a_id = $1 OR user_b_id = $1
	`, userID)
	if err != nil {
		return DeletedAccount{}, err
	}
	for rows.Next() {
		var peer MatchPeer
		if err := rows.Scan(&peer.MatchID, &peer.UserID); err != nil {
			rows.Close()
			return DeletedAccount{}, err
		}
		out.MatchPeers = append(out.MatchPeers, peer)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return DeletedAccount{}, err
	}

	tag, err := tx.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	if err != nil {
		return DeletedAccount{}, err
	}
	if tag.RowsAffected() == 0 {
		return DeletedAccount{}, ErrRepositoryNotFound
	}
	if err := tx.Commit(ctx); err != nil {
		return DeletedAccount{}, err
	}
	return out, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}

func nullableIP(value string) any {
	ip := net.ParseIP(value)
	if ip == nil {
		return nil
	}
	return ip.String()
}
