package photos

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrPhotoNotFound  = errors.New("photo not found")
	ErrTooManyPhotos  = errors.New("photo limit reached")
	ErrLastPhoto      = errors.New("a profile needs at least one photo")
	ErrInvalidReorder = errors.New("photo order must list every photo exactly once")
)

type Repository interface {
	ListByUser(ctx context.Context, userID string) ([]Photo, error)
	ListByUsers(ctx context.Context, userIDs []string) ([]Photo, error)
	Get(ctx context.Context, photoID string) (Photo, error)
	Insert(ctx context.Context, userID, storageKey string, width, height, size int) (Photo, error)
	Replace(ctx context.Context, userID, photoID, storageKey string, width, height, size int) (oldKey string, err error)
	Delete(ctx context.Context, userID, photoID string) (storageKey string, err error)
	Reorder(ctx context.Context, userID string, photoIDs []string) error
	StorageKeysByUser(ctx context.Context, userID string) ([]string, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

const photoColumns = `id, user_id, storage_key, position, width, height, size_bytes, created_at`

func scanPhotos(rows pgx.Rows) ([]Photo, error) {
	defer rows.Close()
	items := make([]Photo, 0)
	for rows.Next() {
		var p Photo
		if err := rows.Scan(&p.ID, &p.UserID, &p.StorageKey, &p.Position, &p.Width, &p.Height, &p.SizeBytes, &p.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *PGRepository) ListByUser(ctx context.Context, userID string) ([]Photo, error) {
	rows, err := r.dbPool.Query(ctx, `
		SELECT `+photoColumns+` FROM photos WHERE user_id = $1 ORDER BY position
	`, userID)
	if err != nil {
		return nil, err
	}
	return scanPhotos(rows)
}

// ListByUsers loads photos for a batch of profiles in one query (no N+1).
func (r *PGRepository) ListByUsers(ctx context.Context, userIDs []string) ([]Photo, error) {
	if len(userIDs) == 0 {
		return []Photo{}, nil
	}
	rows, err := r.dbPool.Query(ctx, `
		SELECT `+photoColumns+` FROM photos WHERE user_id = ANY($1::uuid[]) ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	return scanPhotos(rows)
}

func (r *PGRepository) Get(ctx context.Context, photoID string) (Photo, error) {
	rows, err := r.dbPool.Query(ctx, `SELECT `+photoColumns+` FROM photos WHERE id = $1`, photoID)
	if err != nil {
		return Photo{}, err
	}
	items, err := scanPhotos(rows)
	if err != nil {
		return Photo{}, err
	}
	if len(items) == 0 {
		return Photo{}, ErrPhotoNotFound
	}
	return items[0], nil
}

// lockUserPhotos serialises concurrent photo mutations of one user.
func lockUserPhotos(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('photos:' || $1::text, 0))`, userID)
	return err
}

func (r *PGRepository) Insert(ctx context.Context, userID, storageKey string, width, height, size int) (Photo, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return Photo{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := lockUserPhotos(ctx, tx, userID); err != nil {
		return Photo{}, err
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return Photo{}, err
	}
	if count >= MaxPhotosPerUser {
		return Photo{}, ErrTooManyPhotos
	}

	var p Photo
	err = tx.QueryRow(ctx, `
		INSERT INTO photos (user_id, storage_key, position, width, height, size_bytes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING `+photoColumns,
		userID, storageKey, count, width, height, size,
	).Scan(&p.ID, &p.UserID, &p.StorageKey, &p.Position, &p.Width, &p.Height, &p.SizeBytes, &p.CreatedAt)
	if err != nil {
		return Photo{}, err
	}
	return p, tx.Commit(ctx)
}

func (r *PGRepository) Replace(ctx context.Context, userID, photoID, storageKey string, width, height, size int) (string, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := lockUserPhotos(ctx, tx, userID); err != nil {
		return "", err
	}
	var oldKey string
	err = tx.QueryRow(ctx, `SELECT storage_key FROM photos WHERE id = $1 AND user_id = $2`, photoID, userID).Scan(&oldKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrPhotoNotFound
	}
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE photos SET storage_key = $3, width = $4, height = $5, size_bytes = $6, created_at = NOW()
		WHERE id = $1 AND user_id = $2
	`, photoID, userID, storageKey, width, height, size); err != nil {
		return "", err
	}
	return oldKey, tx.Commit(ctx)
}

func (r *PGRepository) Delete(ctx context.Context, userID, photoID string) (string, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := lockUserPhotos(ctx, tx, userID); err != nil {
		return "", err
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return "", err
	}
	var key string
	var position int
	err = tx.QueryRow(ctx, `
		DELETE FROM photos WHERE id = $1 AND user_id = $2 RETURNING storage_key, position
	`, photoID, userID).Scan(&key, &position)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrPhotoNotFound
	}
	if err != nil {
		return "", err
	}
	if count <= 1 {
		return "", ErrLastPhoto
	}
	if _, err := tx.Exec(ctx, `
		UPDATE photos SET position = position - 1 WHERE user_id = $1 AND position > $2
	`, userID, position); err != nil {
		return "", err
	}
	return key, tx.Commit(ctx)
}

func (r *PGRepository) Reorder(ctx context.Context, userID string, photoIDs []string) error {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := lockUserPhotos(ctx, tx, userID); err != nil {
		return err
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return err
	}
	if count != len(photoIDs) {
		return ErrInvalidReorder
	}
	for position, id := range photoIDs {
		tag, err := tx.Exec(ctx, `UPDATE photos SET position = $3 WHERE id = $1 AND user_id = $2`, id, userID, position)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrInvalidReorder
		}
	}
	// The deferred unique (user_id, position) constraint is checked here.
	return tx.Commit(ctx)
}

func (r *PGRepository) StorageKeysByUser(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.dbPool.Query(ctx, `SELECT storage_key FROM photos WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := make([]string, 0)
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, rows.Err()
}
