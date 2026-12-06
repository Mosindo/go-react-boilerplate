package photos

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound      = errors.New("photo not found")
	ErrLimitReached  = errors.New("photo limit reached")
	ErrInvalidOrder  = errors.New("invalid photo order")
	ErrProfileNeeded = errors.New("profile required")
)

type Repository interface {
	List(ctx context.Context, userID string) ([]Photo, error)
	Insert(ctx context.Context, userID, storageKey string, width, height int, size int64) (Photo, error)
	Replace(ctx context.Context, userID, photoID, storageKey string, width, height int, size int64) (oldKey string, photo Photo, err error)
	Delete(ctx context.Context, userID, photoID string) (storageKey string, err error)
	Reorder(ctx context.Context, userID string, photoIDs []string) error
	StorageKey(ctx context.Context, photoID string) (string, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

const photoColumns = `id, user_id, storage_key, position, width, height, size_bytes, created_at`

func scanPhoto(row pgx.Row) (Photo, error) {
	var p Photo
	var pos int16
	err := row.Scan(&p.ID, &p.UserID, &p.StorageKey, &pos, &p.Width, &p.Height, &p.SizeBytes, &p.CreatedAt)
	p.Position = int(pos)
	return p, err
}

func (r *PGRepository) List(ctx context.Context, userID string) ([]Photo, error) {
	rows, err := r.dbPool.Query(ctx, `SELECT `+photoColumns+` FROM photos WHERE user_id = $1 ORDER BY position`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Photo, error) { return scanPhoto(row) })
}

// Insert appends a photo at the next free position. The per-user row lock
// serializes concurrent uploads so the limit cannot be exceeded.
func (r *PGRepository) Insert(ctx context.Context, userID, storageKey string, width, height int, size int64) (Photo, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return Photo{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT TRUE FROM profiles WHERE user_id = $1 FOR UPDATE`, userID).Scan(&exists); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Photo{}, ErrProfileNeeded
		}
		return Photo{}, err
	}

	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return Photo{}, err
	}
	if count >= MaxPhotos {
		return Photo{}, ErrLimitReached
	}

	photo, err := scanPhoto(tx.QueryRow(ctx, `
		INSERT INTO photos (user_id, storage_key, position, width, height, size_bytes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING `+photoColumns, userID, storageKey, count, width, height, size))
	if err != nil {
		return Photo{}, err
	}
	return photo, tx.Commit(ctx)
}

func (r *PGRepository) Replace(ctx context.Context, userID, photoID, storageKey string, width, height int, size int64) (string, Photo, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return "", Photo{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldKey string
	if err := tx.QueryRow(ctx, `SELECT storage_key FROM photos WHERE id = $1 AND user_id = $2 FOR UPDATE`, photoID, userID).Scan(&oldKey); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", Photo{}, ErrNotFound
		}
		return "", Photo{}, err
	}
	photo, err := scanPhoto(tx.QueryRow(ctx, `
		UPDATE photos
		SET storage_key = $3, width = $4, height = $5, size_bytes = $6, updated_at = NOW()
		WHERE id = $1 AND user_id = $2
		RETURNING `+photoColumns, photoID, userID, storageKey, width, height, size))
	if err != nil {
		return "", Photo{}, err
	}
	return oldKey, photo, tx.Commit(ctx)
}

// Delete removes a photo and compacts positions so the main photo is always position 0.
func (r *PGRepository) Delete(ctx context.Context, userID, photoID string) (string, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var key string
	var pos int16
	if err := tx.QueryRow(ctx, `DELETE FROM photos WHERE id = $1 AND user_id = $2 RETURNING storage_key, position`, photoID, userID).Scan(&key, &pos); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	if _, err := tx.Exec(ctx, `SET CONSTRAINTS uq_photos_user_position DEFERRED`); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `UPDATE photos SET position = position - 1 WHERE user_id = $1 AND position > $2`, userID, pos); err != nil {
		return "", err
	}
	return key, tx.Commit(ctx)
}

// Reorder applies a full permutation of the user's photos; the first becomes the main photo.
func (r *PGRepository) Reorder(ctx context.Context, userID string, photoIDs []string) error {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `SELECT id::text FROM photos WHERE user_id = $1 FOR UPDATE`, userID)
	if err != nil {
		return err
	}
	current, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	if len(current) != len(photoIDs) {
		return ErrInvalidOrder
	}
	owned := make(map[string]bool, len(current))
	for _, id := range current {
		owned[id] = true
	}
	for _, id := range photoIDs {
		if !owned[id] {
			return ErrInvalidOrder
		}
		delete(owned, id) // also rejects duplicates
	}

	if _, err := tx.Exec(ctx, `SET CONSTRAINTS uq_photos_user_position DEFERRED`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE photos p
		SET position = o.ord - 1, updated_at = NOW()
		FROM unnest($2::uuid[]) WITH ORDINALITY AS o(id, ord)
		WHERE p.id = o.id AND p.user_id = $1
	`, userID, photoIDs); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) StorageKey(ctx context.Context, photoID string) (string, error) {
	var key string
	if err := r.dbPool.QueryRow(ctx, `SELECT storage_key FROM photos WHERE id = $1`, photoID).Scan(&key); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	return key, nil
}
