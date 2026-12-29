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
	errRepoEmailExists = errors.New("auth: email already exists")
	errRepoEmailBanned = errors.New("auth: email banned")
	errRepoNotFound    = errors.New("auth: not found")
)

type StoredUserWithPassword struct {
	User         User
	PasswordHash string
}

type StoredSession struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
}

type ResetCode struct {
	ID       string
	CodeHash string
}

// MatchPartner identifies an active match that disappears with an account.
type MatchPartner struct {
	MatchID   string
	PartnerID string
}

// DeletedAccount lists what must be cleaned up outside the database.
type DeletedAccount struct {
	StorageKeys []string
	Partners    []MatchPartner
}

type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (User, error)
	GetUserAuthByEmail(ctx context.Context, email string) (StoredUserWithPassword, error)
	GetUserAuthByID(ctx context.Context, userID string) (StoredUserWithPassword, error)
	GetMe(ctx context.Context, userID string) (Me, error)
	CreateSession(ctx context.Context, userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error)
	RotateSession(ctx context.Context, currentHash, nextHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error)
	RevokeSessionByTokenHash(ctx context.Context, tokenHash string) (StoredSession, error)
	SessionActive(ctx context.Context, userID, sessionID string) (bool, error)
	CreateResetCode(ctx context.Context, userID, codeHash string, expiresAt time.Time, minInterval time.Duration) (bool, error)
	ActiveResetCode(ctx context.Context, userID string) (ResetCode, error)
	ClaimResetAttempt(ctx context.Context, codeID string, maxAttempts int) (bool, error)
	PurgeExpired(ctx context.Context) error
	CompletePasswordReset(ctx context.Context, userID, codeID, passwordHash string) error
	ChangePassword(ctx context.Context, userID, keepSessionID, currentHash, newHash string) error
	DeleteUser(ctx context.Context, userID string) (DeletedAccount, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// CreateUser fails with errRepoEmailBanned when a moderator banned the email.
func (r *PGRepository) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
	var user User
	err := r.db.QueryRow(ctx, `
		INSERT INTO users (email, password_hash)
		SELECT $1, $2
		WHERE NOT EXISTS (SELECT 1 FROM banned_emails WHERE email_hash = $3)
		RETURNING id, email, created_at
	`, email, passwordHash, hashToken(email)).Scan(&user.ID, &user.Email, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, errRepoEmailBanned
		}
		if isUniqueViolation(err) {
			return User{}, errRepoEmailExists
		}
		return User{}, err
	}
	return user, nil
}

func (r *PGRepository) GetUserAuthByEmail(ctx context.Context, email string) (StoredUserWithPassword, error) {
	return r.getUserAuth(ctx, `WHERE email = $1`, email)
}

func (r *PGRepository) GetUserAuthByID(ctx context.Context, userID string) (StoredUserWithPassword, error) {
	return r.getUserAuth(ctx, `WHERE id = $1`, userID)
}

func (r *PGRepository) getUserAuth(ctx context.Context, where string, arg string) (StoredUserWithPassword, error) {
	var stored StoredUserWithPassword
	err := r.db.QueryRow(ctx, `SELECT id, email, created_at, password_hash FROM users `+where, arg).
		Scan(&stored.User.ID, &stored.User.Email, &stored.User.CreatedAt, &stored.PasswordHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StoredUserWithPassword{}, errRepoNotFound
		}
		return StoredUserWithPassword{}, err
	}
	return stored, nil
}

func (r *PGRepository) GetMe(ctx context.Context, userID string) (Me, error) {
	var me Me
	err := r.db.QueryRow(ctx, `
		SELECT u.id, u.email, u.created_at,
		       EXISTS (SELECT 1 FROM profiles p WHERE p.user_id = u.id),
		       EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = u.id)
		FROM users u
		WHERE u.id = $1
	`, userID).Scan(&me.ID, &me.Email, &me.CreatedAt, &me.HasProfile, &me.ProfileComplete)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Me{}, errRepoNotFound
		}
		return Me{}, err
	}
	me.ProfileComplete = me.HasProfile && me.ProfileComplete
	return me, nil
}

func (r *PGRepository) CreateSession(ctx context.Context, userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error) {
	var session StoredSession
	err := r.db.QueryRow(ctx, `
		INSERT INTO sessions (user_id, token_hash, user_agent, ip_address, expires_at, last_used_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, user_id, expires_at
	`, userID, tokenHash, nullableString(userAgent), nullableIP(ipAddress), expiresAt).
		Scan(&session.ID, &session.UserID, &session.ExpiresAt)
	return session, err
}

// RotateSession swaps the refresh token hash atomically. The token it replaces
// stays valid until the new one is used: the client may never have received
// the new one. Any older token is refused.
func (r *PGRepository) RotateSession(ctx context.Context, currentHash, nextHash, userAgent, ipAddress string, expiresAt time.Time) (StoredSession, error) {
	var session StoredSession
	err := r.db.QueryRow(ctx, `
		UPDATE sessions
		SET token_hash = $2,
		    previous_token_hash = $1,
		    user_agent = COALESCE($3, user_agent),
		    ip_address = COALESCE($4, ip_address),
		    expires_at = $5,
		    last_used_at = NOW()
		WHERE (token_hash = $1 OR previous_token_hash = $1)
		  AND revoked_at IS NULL
		  AND expires_at > NOW()
		RETURNING id, user_id, expires_at
	`, currentHash, nextHash, nullableString(userAgent), nullableIP(ipAddress), expiresAt).
		Scan(&session.ID, &session.UserID, &session.ExpiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StoredSession{}, errRepoNotFound
		}
		return StoredSession{}, err
	}
	return session, nil
}

// RevokeSessionByTokenHash accepts the same tokens as RotateSession.
func (r *PGRepository) RevokeSessionByTokenHash(ctx context.Context, tokenHash string) (StoredSession, error) {
	var session StoredSession
	err := r.db.QueryRow(ctx, `
		UPDATE sessions SET revoked_at = NOW()
		WHERE (token_hash = $1 OR previous_token_hash = $1) AND revoked_at IS NULL
		RETURNING id, user_id, expires_at
	`, tokenHash).Scan(&session.ID, &session.UserID, &session.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredSession{}, errRepoNotFound
	}
	return session, err
}

// SessionActive reports whether the session exists, belongs to the user and
// is neither revoked nor expired.
func (r *PGRepository) SessionActive(ctx context.Context, userID, sessionID string) (bool, error) {
	var active bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM sessions
			WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL AND expires_at > NOW()
		)
	`, sessionID, userID).Scan(&active)
	return active, err
}

// CreateResetCode stores a new code unless one was issued less than
// minInterval ago (returns false then). Older unused codes are invalidated.
func (r *PGRepository) CreateResetCode(ctx context.Context, userID, codeHash string, expiresAt time.Time, minInterval time.Duration) (bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	// Serialize requests for the same user.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, userID); err != nil {
		return false, err
	}
	var recent bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM password_reset_codes
			WHERE user_id = $1 AND created_at > NOW() - make_interval(secs => $2)
		)
	`, userID, minInterval.Seconds()).Scan(&recent); err != nil {
		return false, err
	}
	if recent {
		return false, nil
	}
	if _, err := tx.Exec(ctx, `
		UPDATE password_reset_codes SET used_at = NOW() WHERE user_id = $1 AND used_at IS NULL
	`, userID); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO password_reset_codes (user_id, code_hash, expires_at) VALUES ($1, $2, $3)
	`, userID, codeHash, expiresAt); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

func (r *PGRepository) ActiveResetCode(ctx context.Context, userID string) (ResetCode, error) {
	var code ResetCode
	err := r.db.QueryRow(ctx, `
		SELECT id, code_hash
		FROM password_reset_codes
		WHERE user_id = $1 AND used_at IS NULL AND expires_at > NOW()
		ORDER BY created_at DESC
		LIMIT 1
	`, userID).Scan(&code.ID, &code.CodeHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ResetCode{}, errRepoNotFound
		}
		return ResetCode{}, err
	}
	return code, nil
}

// ClaimResetAttempt consumes one attempt before the code is compared, so
// that parallel guesses cannot exceed maxAttempts.
func (r *PGRepository) ClaimResetAttempt(ctx context.Context, codeID string, maxAttempts int) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE password_reset_codes SET attempts = attempts + 1 WHERE id = $1 AND attempts < $2
	`, codeID, maxAttempts)
	return tag.RowsAffected() == 1, err
}

// PurgeExpired deletes sessions and recovery codes that can no longer be
// used; they hold IP addresses and user agents we have no reason to keep.
func (r *PGRepository) PurgeExpired(ctx context.Context) error {
	if _, err := r.db.Exec(ctx, `DELETE FROM sessions WHERE expires_at < NOW() OR revoked_at < NOW() - INTERVAL '1 day'`); err != nil {
		return err
	}
	_, err := r.db.Exec(ctx, `DELETE FROM password_reset_codes WHERE expires_at < NOW() - INTERVAL '1 day'`)
	return err
}

// CompletePasswordReset changes the password, burns the code and revokes
// every session of the user, all in one transaction.
func (r *PGRepository) CompletePasswordReset(ctx context.Context, userID, codeID, passwordHash string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE password_reset_codes SET used_at = NOW()
		WHERE id = $1 AND user_id = $2 AND used_at IS NULL AND expires_at > NOW()
	`, codeID, userID)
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

// ChangePassword replaces currentHash with newHash, revokes every other session
// and burns pending recovery codes. It returns errRepoNotFound when the password
// is no longer currentHash.
func (r *PGRepository) ChangePassword(ctx context.Context, userID, keepSessionID, currentHash, newHash string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE users SET password_hash = $3, updated_at = NOW() WHERE id = $1 AND password_hash = $2
	`, userID, currentHash, newHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errRepoNotFound
	}
	if _, err := tx.Exec(ctx, `
		UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND id <> $2 AND revoked_at IS NULL
	`, userID, keepSessionID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE password_reset_codes SET used_at = NOW() WHERE user_id = $1 AND used_at IS NULL
	`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// DeleteUser removes the account; every personal row cascades. It returns
// the photo storage keys and active match partners so the caller can delete
// files and notify partners.
func (r *PGRepository) DeleteUser(ctx context.Context, userID string) (DeletedAccount, error) {
	return r.deleteUser(ctx, userID, false)
}

// BanUser deletes the account like DeleteUser, refuses its email for future
// sign-ups and closes the open reports against it. Used by cmd/moderate.
func (r *PGRepository) BanUser(ctx context.Context, userID string) (DeletedAccount, error) {
	return r.deleteUser(ctx, userID, true)
}

// UnbanEmail lets a banned email sign up again. It reports whether the email
// was banned.
func (r *PGRepository) UnbanEmail(ctx context.Context, email string) (bool, error) {
	tag, err := r.db.Exec(ctx, `DELETE FROM banned_emails WHERE email_hash = $1`, hashToken(email))
	return tag.RowsAffected() == 1, err
}

func (r *PGRepository) deleteUser(ctx context.Context, userID string, ban bool) (DeletedAccount, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DeletedAccount{}, err
	}
	defer tx.Rollback(ctx)

	// Photo uploads hold this lock too: without it, a photo inserted while the
	// account is being deleted would leave its file behind.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM profiles WHERE user_id = $1 FOR UPDATE`, userID); err != nil {
		return DeletedAccount{}, err
	}

	var result DeletedAccount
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
		result.StorageKeys = append(result.StorageKeys, key)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return DeletedAccount{}, err
	}

	rows, err = tx.Query(ctx, `
		SELECT id, CASE WHEN user_a_id = $1 THEN user_b_id ELSE user_a_id END
		FROM matches
		WHERE (user_a_id = $1 OR user_b_id = $1) AND unmatched_at IS NULL
	`, userID)
	if err != nil {
		return DeletedAccount{}, err
	}
	for rows.Next() {
		var p MatchPartner
		if err := rows.Scan(&p.MatchID, &p.PartnerID); err != nil {
			rows.Close()
			return DeletedAccount{}, err
		}
		result.Partners = append(result.Partners, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return DeletedAccount{}, err
	}

	if ban {
		// Before the deletion, which detaches the reports from the account.
		if _, err := tx.Exec(ctx, `
			UPDATE reports SET status = 'actioned', reviewed_at = NOW() WHERE reported_id = $1 AND status = 'open'
		`, userID); err != nil {
			return DeletedAccount{}, err
		}
	}
	var email string
	err = tx.QueryRow(ctx, `DELETE FROM users WHERE id = $1 RETURNING email`, userID).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		return DeletedAccount{}, errRepoNotFound
	}
	if err != nil {
		return DeletedAccount{}, err
	}
	if ban {
		if _, err := tx.Exec(ctx, `
			INSERT INTO banned_emails (email_hash) VALUES ($1) ON CONFLICT DO NOTHING
		`, hashToken(email)); err != nil {
			return DeletedAccount{}, err
		}
	}
	return result, tx.Commit(ctx)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func nullableString(value string) any {
	if len(value) > 512 {
		value = value[:512]
	}
	// Header values are arbitrary bytes and the cut above may split a rune;
	// PostgreSQL rejects invalid UTF-8.
	value = strings.ToValidUTF8(value, "")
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
