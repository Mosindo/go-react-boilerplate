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

type storedSession struct {
	ID     string
	UserID string
}

// removedMatch is a match dissolved by an account deletion.
type removedMatch struct {
	MatchID string
	OtherID string
}

type storedResetToken struct {
	ID       string
	CodeHash string
	Attempts int
}

type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (User, error)
	GetUserAuthByEmail(ctx context.Context, email string) (User, string, error)
	GetUserAuthByID(ctx context.Context, userID string) (User, string, error)
	CreateSession(ctx context.Context, userID, tokenHash, userAgent, ip string, expiresAt time.Time) (string, error)
	GetActiveSessionByTokenHash(ctx context.Context, tokenHash string) (storedSession, error)
	RotateSessionToken(ctx context.Context, sessionID, currentHash, nextHash, userAgent, ip string, expiresAt time.Time) error
	RevokeSessionByTokenHash(ctx context.Context, tokenHash string) (storedSession, error)
	IsSessionActive(ctx context.Context, sessionID, userID string) (bool, error)
	LatestResetTokenCreatedAt(ctx context.Context, userID string) (*time.Time, error)
	CreateResetToken(ctx context.Context, userID, codeHash string, expiresAt time.Time) error
	GetActiveResetToken(ctx context.Context, userID string) (storedResetToken, error)
	ReserveResetAttempt(ctx context.Context, tokenID string, max int) (bool, error)
	ConsumeResetTokenAndSetPassword(ctx context.Context, tokenID, userID, passwordHash string) error
	UpdatePasswordRevokingOtherSessions(ctx context.Context, userID, passwordHash, keepSessionID string) ([]string, error)
	DeleteUser(ctx context.Context, userID string) ([]string, []removedMatch, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
	var user User
	err := r.db.QueryRow(ctx, `
		INSERT INTO users (email, password_hash) VALUES ($1, $2)
		RETURNING id, email, created_at
	`, email, passwordHash).Scan(&user.ID, &user.Email, &user.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return User{}, errRepoEmailExists
		}
		return User{}, err
	}
	return user, nil
}

func (r *PGRepository) getUserAuth(ctx context.Context, where string, arg string) (User, string, error) {
	var user User
	var hash string
	err := r.db.QueryRow(ctx, `SELECT id, email, created_at, password_hash FROM users WHERE `+where+` = $1`, arg).
		Scan(&user.ID, &user.Email, &user.CreatedAt, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, "", errRepoNotFound
	}
	return user, hash, err
}

func (r *PGRepository) GetUserAuthByEmail(ctx context.Context, email string) (User, string, error) {
	return r.getUserAuth(ctx, "email", email)
}

func (r *PGRepository) GetUserAuthByID(ctx context.Context, userID string) (User, string, error) {
	return r.getUserAuth(ctx, "id", userID)
}

func (r *PGRepository) CreateSession(ctx context.Context, userID, tokenHash, userAgent, ip string, expiresAt time.Time) (string, error) {
	var id string
	err := r.db.QueryRow(ctx, `
		INSERT INTO sessions (user_id, token_hash, user_agent, ip_address, expires_at, last_used_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id
	`, userID, tokenHash, nullableString(truncate(userAgent, 256)), nullableIP(ip), expiresAt).Scan(&id)
	return id, err
}

func (r *PGRepository) GetActiveSessionByTokenHash(ctx context.Context, tokenHash string) (storedSession, error) {
	var s storedSession
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id FROM sessions
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()
	`, tokenHash).Scan(&s.ID, &s.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedSession{}, errRepoNotFound
	}
	return s, err
}

// RotateSessionToken swaps the refresh token atomically; matching on the
// current hash makes concurrent refreshes with the same token fail safely.
func (r *PGRepository) RotateSessionToken(ctx context.Context, sessionID, currentHash, nextHash, userAgent, ip string, expiresAt time.Time) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE sessions
		SET token_hash = $3,
		    user_agent = COALESCE($4, user_agent),
		    ip_address = COALESCE($5, ip_address),
		    expires_at = $6,
		    last_used_at = NOW()
		WHERE id = $1 AND token_hash = $2 AND revoked_at IS NULL
	`, sessionID, currentHash, nextHash, nullableString(truncate(userAgent, 256)), nullableIP(ip), expiresAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errRepoNotFound
	}
	return nil
}

func (r *PGRepository) RevokeSessionByTokenHash(ctx context.Context, tokenHash string) (storedSession, error) {
	var s storedSession
	err := r.db.QueryRow(ctx, `
		UPDATE sessions SET revoked_at = NOW() WHERE token_hash = $1 AND revoked_at IS NULL
		RETURNING id, user_id
	`, tokenHash).Scan(&s.ID, &s.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedSession{}, errRepoNotFound
	}
	return s, err
}

func (r *PGRepository) IsSessionActive(ctx context.Context, sessionID, userID string) (bool, error) {
	var active bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM sessions
			WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL AND expires_at > NOW()
		)
	`, sessionID, userID).Scan(&active)
	return active, err
}

func (r *PGRepository) LatestResetTokenCreatedAt(ctx context.Context, userID string) (*time.Time, error) {
	var createdAt *time.Time
	err := r.db.QueryRow(ctx, `
		SELECT MAX(created_at) FROM password_reset_tokens WHERE user_id = $1
	`, userID).Scan(&createdAt)
	return createdAt, err
}

func (r *PGRepository) CreateResetToken(ctx context.Context, userID, codeHash string, expiresAt time.Time) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE password_reset_tokens SET used_at = NOW() WHERE user_id = $1 AND used_at IS NULL
		`, userID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO password_reset_tokens (user_id, code_hash, expires_at) VALUES ($1, $2, $3)
		`, userID, codeHash, expiresAt)
		return err
	})
}

func (r *PGRepository) GetActiveResetToken(ctx context.Context, userID string) (storedResetToken, error) {
	var t storedResetToken
	err := r.db.QueryRow(ctx, `
		SELECT id, code_hash, attempts FROM password_reset_tokens
		WHERE user_id = $1 AND used_at IS NULL AND expires_at > NOW()
		ORDER BY created_at DESC
		LIMIT 1
	`, userID).Scan(&t.ID, &t.CodeHash, &t.Attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedResetToken{}, errRepoNotFound
	}
	return t, err
}

// ReserveResetAttempt atomically consumes one attempt; concurrent guesses
// cannot exceed the cap because the check and increment are one statement.
func (r *PGRepository) ReserveResetAttempt(ctx context.Context, tokenID string, max int) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE password_reset_tokens SET attempts = attempts + 1
		WHERE id = $1 AND attempts < $2 AND used_at IS NULL
	`, tokenID, max)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (r *PGRepository) ConsumeResetTokenAndSetPassword(ctx context.Context, tokenID, userID, passwordHash string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE password_reset_tokens SET used_at = NOW()
			WHERE id = $1 AND user_id = $2 AND used_at IS NULL AND expires_at > NOW()
		`, tokenID, userID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errRepoNotFound
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, passwordHash); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
		return err
	})
}

func (r *PGRepository) UpdatePasswordRevokingOtherSessions(ctx context.Context, userID, passwordHash, keepSessionID string) ([]string, error) {
	var revoked []string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, passwordHash); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			UPDATE sessions SET revoked_at = NOW()
			WHERE user_id = $1 AND id <> $2 AND revoked_at IS NULL
			RETURNING id
		`, userID, keepSessionID)
		if err != nil {
			return err
		}
		revoked, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	return revoked, err
}

// DeleteUser removes the account; every user-owned row cascades (profile,
// photos, swipes, matches, conversations, messages, blocks, notifications,
// sessions). It returns the photo storage keys so files can be removed too.
func (r *PGRepository) DeleteUser(ctx context.Context, userID string) ([]string, []removedMatch, error) {
	var keys []string
	var matches []removedMatch
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT storage_key FROM photos WHERE user_id = $1`, userID)
		if err != nil {
			return err
		}
		keys, err = pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `
			SELECT id, CASE WHEN user_low_id = $1 THEN user_high_id ELSE user_low_id END
			FROM matches WHERE user_low_id = $1 OR user_high_id = $1
		`, userID)
		if err != nil {
			return err
		}
		matches, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (removedMatch, error) {
			var m removedMatch
			err := row.Scan(&m.MatchID, &m.OtherID)
			return m, err
		})
		if err != nil {
			return err
		}
		// Other members' notifications pointing at the deleted account.
		if _, err := tx.Exec(ctx, `
			DELETE FROM notifications
			WHERE data->>'matchId' IN (SELECT id::TEXT FROM matches WHERE user_low_id = $1 OR user_high_id = $1)
			   OR data->>'conversationId' IN (
				SELECT c.id::TEXT FROM conversations c JOIN matches m ON m.id = c.match_id
				WHERE m.user_low_id = $1 OR m.user_high_id = $1)
		`, userID); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errRepoNotFound
		}
		return nil
	})
	return keys, matches, err
}

func nullableString(value string) any {
	if value == "" {
		return nil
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

func truncate(value string, max int) string {
	if len(value) > max {
		return value[:max]
	}
	return value
}
