package photos

import (
	"context"
	"errors"

	"example.com/api/internal/features/profiles"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errRepoNotFound = errors.New("photo not found")
	errRepoLimit    = errors.New("photo limit reached")
	errRepoMismatch = errors.New("photo set mismatch")
)

type Repository interface {
	List(ctx context.Context, userID string) ([]profiles.PhotoRow, error)
	Insert(ctx context.Context, userID, storageKey string, width, height, size int) (profiles.PhotoRow, error)
	Replace(ctx context.Context, userID, photoID, storageKey string, width, height, size int) (oldKey string, row profiles.PhotoRow, err error)
	Delete(ctx context.Context, userID, photoID string) (storageKey string, err error)
	Reorder(ctx context.Context, userID string, ids []string) error
	StorageKeys(ctx context.Context, userID string) ([]string, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

const photoColumns = `id, user_id, storage_key, position, width, height`

func scanPhoto(row pgx.Row) (profiles.PhotoRow, error) {
	var p profiles.PhotoRow
	err := row.Scan(&p.ID, &p.UserID, &p.StorageKey, &p.Position, &p.Width, &p.Height)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, errRepoNotFound
	}
	return p, err
}

func (r *PGRepository) List(ctx context.Context, userID string) ([]profiles.PhotoRow, error) {
	rows, err := r.db.Query(ctx, `SELECT `+photoColumns+` FROM photos WHERE user_id = $1 ORDER BY position`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (profiles.PhotoRow, error) { return scanPhoto(row) })
}

// lockUser serialises photo writes of one user so limits and positions stay
// consistent under concurrent requests.
func lockUser(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, userID)
	return err
}

func (r *PGRepository) Insert(ctx context.Context, userID, storageKey string, width, height, size int) (profiles.PhotoRow, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return profiles.PhotoRow{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := lockUser(ctx, tx, userID); err != nil {
		return profiles.PhotoRow{}, err
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return profiles.PhotoRow{}, err
	}
	if count >= MaxPhotos {
		return profiles.PhotoRow{}, errRepoLimit
	}
	row, err := scanPhoto(tx.QueryRow(ctx, `
		INSERT INTO photos (user_id, storage_key, position, width, height, size_bytes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING `+photoColumns, userID, storageKey, count, width, height, size))
	if err != nil {
		return profiles.PhotoRow{}, err
	}
	return row, tx.Commit(ctx)
}

func (r *PGRepository) Replace(ctx context.Context, userID, photoID, storageKey string, width, height, size int) (string, profiles.PhotoRow, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", profiles.PhotoRow{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	var oldKey string
	if err := tx.QueryRow(ctx, `SELECT storage_key FROM photos WHERE id = $1 AND user_id = $2 FOR UPDATE`, photoID, userID).Scan(&oldKey); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", profiles.PhotoRow{}, errRepoNotFound
		}
		return "", profiles.PhotoRow{}, err
	}
	row, err := scanPhoto(tx.QueryRow(ctx, `
		UPDATE photos SET storage_key = $3, width = $4, height = $5, size_bytes = $6, created_at = NOW()
		WHERE id = $1 AND user_id = $2
		RETURNING `+photoColumns, photoID, userID, storageKey, width, height, size))
	if err != nil {
		return "", profiles.PhotoRow{}, err
	}
	return oldKey, row, tx.Commit(ctx)
}

func (r *PGRepository) Delete(ctx context.Context, userID, photoID string) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := lockUser(ctx, tx, userID); err != nil {
		return "", err
	}
	var key string
	var position int
	err = tx.QueryRow(ctx, `DELETE FROM photos WHERE id = $1 AND user_id = $2 RETURNING storage_key, position`, photoID, userID).Scan(&key, &position)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errRepoNotFound
		}
		return "", err
	}
	if _, err := tx.Exec(ctx, `UPDATE photos SET position = position - 1 WHERE user_id = $1 AND position > $2`, userID, position); err != nil {
		return "", err
	}
	return key, tx.Commit(ctx)
}

// Reorder assigns positions from the given order; ids must be exactly the
// user's current photos.
func (r *PGRepository) Reorder(ctx context.Context, userID string, ids []string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := lockUser(ctx, tx, userID); err != nil {
		return err
	}
	var total, matching int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE id = ANY($2::uuid[]))
		FROM photos WHERE user_id = $1
	`, userID, ids).Scan(&total, &matching); err != nil {
		return err
	}
	if total != len(ids) || matching != len(ids) {
		return errRepoMismatch
	}
	if _, err := tx.Exec(ctx, `
		UPDATE photos p SET position = o.ord - 1
		FROM unnest($2::uuid[]) WITH ORDINALITY AS o(id, ord)
		WHERE p.id = o.id AND p.user_id = $1
	`, userID, ids); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) StorageKeys(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.db.Query(ctx, `SELECT storage_key FROM photos WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
