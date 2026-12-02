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
	ErrRepoEmailTaken  = errors.New("email already exists")
	ErrRepoNotFound    = errors.New("not found")
	ErrRepoSessionGone = errors.New("session not found")
)

type StoredUser struct {
	ID                 string
	Email              string
	PasswordHash       string
	CreatedAt          time.Time
	OnboardingComplete bool
}

type StoredSession struct {
	ID     string
	UserID string
}

type StoredResetToken struct {
	ID        string
	TokenHash string
	Attempts  int
}

type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (StoredUser, error)
	GetUserByEmail(ctx context.Context, email string) (StoredUser, error)
	GetUserByID(ctx context.Context, userID string) (StoredUser, error)
	TouchLastActive(ctx context.Context, userID string) error
	CreateSession(ctx context.Context, userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error)
	GetActiveSessionByTokenHash(ctx context.Context, tokenHash string) (StoredSession, error)
	RotateSessionToken(ctx context.Context, sessionID, currentHash, nextHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error)
	RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error
	UpdatePassword(ctx context.Context, userID, passwordHash, keepSessionID string) error
	ReplaceResetToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	GetActiveResetToken(ctx context.Context, userID string) (StoredResetToken, error)
	ConsumeResetToken(ctx context.Context, tokenID, userID, passwordHash string) error
	DeleteUser(ctx context.Context, userID string) (photoKeys []string, err error)
	ClaimResetAttempt(ctx context.Context, tokenID string) (bool, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

const userColumns = `
	u.id, u.email, u.password_hash, u.created_at,
	(EXISTS (SELECT 1 FROM profiles p WHERE p.user_id = u.id)
	 AND EXISTS (SELECT 1 FROM preferences pr WHERE pr.user_id = u.id)
	 AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = u.id)) AS onboarding_complete`

func scanUser(row pgx.Row) (StoredUser, error) {
	var u StoredUser
	if err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.OnboardingComplete); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StoredUser{}, ErrRepoNotFound
		}
		return StoredUser{}, err
	}
	return u, nil
}

func (r *PGRepository) CreateUser(ctx context.Context, email, passwordHash string) (StoredUser, error) {
	var u StoredUser
	err := r.db.QueryRow(ctx, `
		INSERT INTO users (email, password_hash) VALUES ($1, $2)
		RETURNING id, email, password_hash, created_at
	`, email, passwordHash).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return StoredUser{}, ErrRepoEmailTaken
		}
		return StoredUser{}, err
	}
	return u, nil
}

func (r *PGRepository) GetUserByEmail(ctx context.Context, email string) (StoredUser, error) {
	return scanUser(r.db.QueryRow(ctx, `SELECT `+userColumns+` FROM users u WHERE u.email = $1`, email))
}

func (r *PGRepository) GetUserByID(ctx context.Context, userID string) (StoredUser, error) {
	return scanUser(r.db.QueryRow(ctx, `SELECT `+userColumns+` FROM users u WHERE u.id = $1`, userID))
}

// TouchLastActive records activity at most every few minutes to keep writes cheap.
func (r *PGRepository) TouchLastActive(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET last_active_at = NOW()
		WHERE id = $1 AND last_active_at < NOW() - INTERVAL '5 minutes'
	`, userID)
	return err
}

func (r *PGRepository) CreateSession(ctx context.Context, userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error) {
	var s StoredSession
	err := r.db.QueryRow(ctx, `
		INSERT INTO sessions (user_id, token_hash, user_agent, ip_address, expires_at, last_used_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, user_id
	`, userID, tokenHash, nullableString(truncate(userAgent, 255)), nullableIP(ipAddress), expiresAt).Scan(&s.ID, &s.UserID)
	return s, err
}

func (r *PGRepository) GetActiveSessionByTokenHash(ctx context.Context, tokenHash string) (StoredSession, error) {
	var s StoredSession
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id FROM sessions
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()
	`, tokenHash).Scan(&s.ID, &s.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredSession{}, ErrRepoSessionGone
	}
	return s, err
}

// RotateSessionToken swaps the refresh token atomically; the current hash is part of the
// predicate so two concurrent refreshes with the same token cannot both succeed.
func (r *PGRepository) RotateSessionToken(ctx context.Context, sessionID, currentHash, nextHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error) {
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
	`, sessionID, currentHash, nextHash, nullableString(truncate(userAgent, 255)), nullableIP(ipAddress), expiresAt).Scan(&s.ID, &s.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredSession{}, ErrRepoSessionGone
	}
	return s, err
}

func (r *PGRepository) RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error {
	_, err := r.db.Exec(ctx, `UPDATE sessions SET revoked_at = NOW() WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash)
	return err
}

// UpdatePassword changes the hash and revokes every other session of the user.
func (r *PGRepository) UpdatePassword(ctx context.Context, userID, passwordHash, keepSessionID string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, passwordHash); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE sessions SET revoked_at = NOW()
			WHERE user_id = $1 AND revoked_at IS NULL AND ($2 = '' OR id::text <> $2)
		`, userID, keepSessionID)
		return err
	})
}

func (r *PGRepository) ReplaceResetToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE password_reset_tokens SET used_at = NOW() WHERE user_id = $1 AND used_at IS NULL`, userID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO password_reset_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`, userID, tokenHash, expiresAt)
		return err
	})
}

func (r *PGRepository) GetActiveResetToken(ctx context.Context, userID string) (StoredResetToken, error) {
	var t StoredResetToken
	err := r.db.QueryRow(ctx, `
		SELECT id, token_hash, attempts FROM password_reset_tokens
		WHERE user_id = $1 AND used_at IS NULL AND expires_at > NOW()
		ORDER BY created_at DESC LIMIT 1
	`, userID).Scan(&t.ID, &t.TokenHash, &t.Attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredResetToken{}, ErrRepoNotFound
	}
	return t, err
}

func (r *PGRepository) ConsumeResetToken(ctx context.Context, tokenID, userID, passwordHash string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE password_reset_tokens SET used_at = NOW() WHERE id = $1 AND used_at IS NULL`, tokenID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrRepoNotFound
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, passwordHash); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
		return err
	})
}

// DeleteUser removes the account; foreign keys cascade to profile, photos rows, swipes,
// matches, conversations, messages, blocks and notifications. Reports keep their text but
// lose the link. It returns the photo storage keys so files can be removed afterwards.
func (r *PGRepository) DeleteUser(ctx context.Context, userID string) ([]string, error) {
	var keys []string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT storage_key FROM photos WHERE user_id = $1`, userID)
		if err != nil {
			return err
		}
		keys, err = pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		// Other members' "new match" notifications mention this member: remove them too.
		if _, err := tx.Exec(ctx, `DELETE FROM notifications WHERE data->>'userId' = $1::text`, userID); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrRepoNotFound
		}
		return nil
	})
	return keys, err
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
	if len(value) <= max {
		return value
	}
	return value[:max]
}

// ClaimResetAttempt atomically consumes one of the limited verification attempts of a reset
// token, so parallel guesses cannot exceed the limit.
func (r *PGRepository) ClaimResetAttempt(ctx context.Context, tokenID string) (bool, error) {
	tag, err := r.db.Exec(ctx, `UPDATE password_reset_tokens SET attempts = attempts + 1 WHERE id = $1 AND attempts < 5 AND used_at IS NULL`, tokenID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// SessionActive is used by the auth middleware to reject revoked sessions.
func (r *PGRepository) SessionActive(ctx context.Context, sessionID, userID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM sessions WHERE id::text = $1 AND user_id::text = $2 AND revoked_at IS NULL AND expires_at > NOW())
	`, sessionID, userID).Scan(&ok)
	return ok, err
}
