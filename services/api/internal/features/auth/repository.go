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
	ErrRepositoryNotFound    = errors.New("auth record not found")
)

type StoredSession struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
}

type StoredReset struct {
	ID       string
	CodeHash string
	Attempts int
}

// DeletedAccount lists what must be cleaned up outside the database after an
// account deletion.
type DeletedAccount struct {
	PhotoKeys    []string
	MatchedUsers map[string]string // matchId -> other user id
}

type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (User, error)
	GetPasswordHashByEmail(ctx context.Context, email string) (string, string, error)
	GetPasswordHashByID(ctx context.Context, userID string) (string, error)
	GetUserByID(ctx context.Context, userID string) (User, error)
	CreateSession(ctx context.Context, userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error)
	RotateSession(ctx context.Context, currentHash, nextHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error)
	RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error
	SessionActive(ctx context.Context, sessionID, userID string) (bool, error)
	CreatePasswordReset(ctx context.Context, userID, codeHash string, expiresAt time.Time) error
	GetActivePasswordReset(ctx context.Context, userID string) (StoredReset, error)
	IncrementResetAttempts(ctx context.Context, resetID string) error
	CompletePasswordReset(ctx context.Context, userID, resetID, passwordHash string) error
	DeleteUser(ctx context.Context, userID string) (DeletedAccount, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

const userColumns = `
	u.id, u.email, u.created_at,
	EXISTS (SELECT 1 FROM profiles p WHERE p.user_id = u.id)
	  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = u.id)`

func scanUser(row pgx.Row) (User, error) {
	var user User
	err := row.Scan(&user.ID, &user.Email, &user.CreatedAt, &user.ProfileCompleted)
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
		RETURNING id, email, created_at
	`, email, passwordHash).Scan(&user.ID, &user.Email, &user.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return User{}, ErrRepositoryEmailExists
		}
		return User{}, err
	}
	return user, nil
}

func (r *PGRepository) GetPasswordHashByEmail(ctx context.Context, email string) (string, string, error) {
	var userID, hash string
	err := r.dbPool.QueryRow(ctx, `SELECT id, password_hash FROM users WHERE email = $1`, email).Scan(&userID, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrRepositoryNotFound
	}
	return userID, hash, err
}

func (r *PGRepository) GetPasswordHashByID(ctx context.Context, userID string) (string, error) {
	var hash string
	err := r.dbPool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrRepositoryNotFound
	}
	return hash, err
}

func (r *PGRepository) GetUserByID(ctx context.Context, userID string) (User, error) {
	return scanUser(r.dbPool.QueryRow(ctx, `SELECT `+userColumns+` FROM users u WHERE u.id = $1`, userID))
}

func (r *PGRepository) CreateSession(ctx context.Context, userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error) {
	var session StoredSession
	err := r.dbPool.QueryRow(ctx, `
		INSERT INTO sessions (user_id, token_hash, user_agent, ip_address, expires_at, last_used_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, user_id, expires_at
	`, userID, tokenHash, nullableString(userAgent), nullableIP(ipAddress), expiresAt).Scan(&session.ID, &session.UserID, &session.ExpiresAt)
	return session, err
}

// RotateSession atomically swaps the refresh token hash of an active session.
// A refresh token can therefore be used exactly once.
func (r *PGRepository) RotateSession(ctx context.Context, currentHash, nextHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error) {
	var session StoredSession
	err := r.dbPool.QueryRow(ctx, `
		UPDATE sessions
		SET token_hash = $2,
		    user_agent = COALESCE($3, user_agent),
		    ip_address = COALESCE($4, ip_address),
		    expires_at = $5,
		    last_used_at = NOW()
		WHERE token_hash = $1
		  AND revoked_at IS NULL
		  AND expires_at > NOW()
		RETURNING id, user_id, expires_at
	`, currentHash, nextHash, nullableString(userAgent), nullableIP(ipAddress), expiresAt).Scan(&session.ID, &session.UserID, &session.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredSession{}, ErrRepositoryNotFound
	}
	return session, err
}

func (r *PGRepository) RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error {
	tag, err := r.dbPool.Exec(ctx, `
		UPDATE sessions SET revoked_at = NOW() WHERE token_hash = $1 AND revoked_at IS NULL
	`, tokenHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRepositoryNotFound
	}
	return nil
}

func (r *PGRepository) SessionActive(ctx context.Context, sessionID, userID string) (bool, error) {
	var active bool
	err := r.dbPool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM sessions
			WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL AND expires_at > NOW()
		)
	`, sessionID, userID).Scan(&active)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" { // malformed uuid
			return false, nil
		}
		return false, err
	}
	return active, nil
}

func (r *PGRepository) CreatePasswordReset(ctx context.Context, userID, codeHash string, expiresAt time.Time) error {
	return pgx.BeginFunc(ctx, r.dbPool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE password_resets SET used_at = NOW() WHERE user_id = $1 AND used_at IS NULL
		`, userID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO password_resets (user_id, code_hash, expires_at) VALUES ($1, $2, $3)
		`, userID, codeHash, expiresAt)
		return err
	})
}

func (r *PGRepository) GetActivePasswordReset(ctx context.Context, userID string) (StoredReset, error) {
	var reset StoredReset
	err := r.dbPool.QueryRow(ctx, `
		SELECT id, code_hash, attempts
		FROM password_resets
		WHERE user_id = $1 AND used_at IS NULL AND expires_at > NOW()
		ORDER BY created_at DESC
		LIMIT 1
	`, userID).Scan(&reset.ID, &reset.CodeHash, &reset.Attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredReset{}, ErrRepositoryNotFound
	}
	return reset, err
}

func (r *PGRepository) IncrementResetAttempts(ctx context.Context, resetID string) error {
	_, err := r.dbPool.Exec(ctx, `UPDATE password_resets SET attempts = attempts + 1 WHERE id = $1`, resetID)
	return err
}

// CompletePasswordReset updates the password, consumes the code and revokes
// every session of the user in one transaction.
func (r *PGRepository) CompletePasswordReset(ctx context.Context, userID, resetID, passwordHash string) error {
	return pgx.BeginFunc(ctx, r.dbPool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE password_resets SET used_at = NOW() WHERE id = $1 AND used_at IS NULL
		`, resetID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrRepositoryNotFound
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, passwordHash); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
		return err
	})
}

// DeleteUser removes the user; ON DELETE CASCADE removes profile, preferences,
// photos rows, swipes, matches, messages, blocks, sessions and notifications.
// Reports keep their history with the user reference nulled.
func (r *PGRepository) DeleteUser(ctx context.Context, userID string) (DeletedAccount, error) {
	result := DeletedAccount{MatchedUsers: map[string]string{}}
	err := pgx.BeginFunc(ctx, r.dbPool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT storage_key FROM photos WHERE user_id = $1`, userID)
		if err != nil {
			return err
		}
		keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		result.PhotoKeys = keys

		rows, err = tx.Query(ctx, `
			SELECT id, CASE WHEN user_low = $1 THEN user_high ELSE user_low END
			FROM matches WHERE user_low = $1 OR user_high = $1
		`, userID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var matchID, otherID string
			if err := rows.Scan(&matchID, &otherID); err != nil {
				rows.Close()
				return err
			}
			result.MatchedUsers[matchID] = otherID
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		tag, err := tx.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrRepositoryNotFound
		}
		return nil
	})
	return result, err
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	if len(value) > 512 {
		return value[:512]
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
