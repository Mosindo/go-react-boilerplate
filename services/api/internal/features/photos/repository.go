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
	ErrLastPhoto     = errors.New("cannot delete last photo")
	ErrInvalidOrder  = errors.New("invalid photo order")
	MaxPhotosPerUser = 6
)

type StoredPhoto struct {
	ID         string
	StorageKey string
	Width      int
	Height     int
	Position   int
}

type NewPhoto struct {
	StorageKey string
	SizeBytes  int
	Width      int
	Height     int
}

type Repository interface {
	List(ctx context.Context, userID string) ([]StoredPhoto, error)
	Insert(ctx context.Context, userID string, photo NewPhoto) (StoredPhoto, error)
	Replace(ctx context.Context, userID, photoID string, photo NewPhoto) (oldKey string, err error)
	Delete(ctx context.Context, userID, photoID string) (storageKey string, err error)
	Reorder(ctx context.Context, userID string, orderedIDs []string) error
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

func (r *PGRepository) List(ctx context.Context, userID string) ([]StoredPhoto, error) {
	return listPhotos(ctx, r.dbPool, userID)
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func listPhotos(ctx context.Context, q querier, userID string) ([]StoredPhoto, error) {
	rows, err := q.Query(ctx, `
		SELECT id, storage_key, width, height, position FROM photos WHERE user_id = $1 ORDER BY position
	`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (StoredPhoto, error) {
		var p StoredPhoto
		err := row.Scan(&p.ID, &p.StorageKey, &p.Width, &p.Height, &p.Position)
		return p, err
	})
}

// lockUser serialises concurrent photo mutations of the same user.
func lockUser(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, userID)
	return err
}

func (r *PGRepository) Insert(ctx context.Context, userID string, photo NewPhoto) (StoredPhoto, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return StoredPhoto{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockUser(ctx, tx, userID); err != nil {
		return StoredPhoto{}, err
	}

	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return StoredPhoto{}, err
	}
	if count >= MaxPhotosPerUser {
		return StoredPhoto{}, ErrLimitReached
	}

	stored := StoredPhoto{StorageKey: photo.StorageKey, Width: photo.Width, Height: photo.Height, Position: count}
	err = tx.QueryRow(ctx, `
		INSERT INTO photos (user_id, position, storage_key, mime_type, size_bytes, width, height)
		VALUES ($1, $2, $3, 'image/jpeg', $4, $5, $6)
		RETURNING id
	`, userID, count, photo.StorageKey, photo.SizeBytes, photo.Width, photo.Height).Scan(&stored.ID)
	if err != nil {
		return StoredPhoto{}, err
	}
	return stored, tx.Commit(ctx)
}

// Replace locks the row so concurrent replacements of the same photo each
// get back the key they actually replaced (no orphaned file).
func (r *PGRepository) Replace(ctx context.Context, userID, photoID string, photo NewPhoto) (string, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldKey string
	err = tx.QueryRow(ctx, `
		SELECT storage_key FROM photos WHERE id = $1 AND user_id = $2 FOR UPDATE
	`, photoID, userID).Scan(&oldKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE photos SET storage_key = $2, size_bytes = $3, width = $4, height = $5, created_at = NOW()
		WHERE id = $1
	`, photoID, photo.StorageKey, photo.SizeBytes, photo.Width, photo.Height); err != nil {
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
	if err := lockUser(ctx, tx, userID); err != nil {
		return "", err
	}

	photos, err := listPhotos(ctx, tx, userID)
	if err != nil {
		return "", err
	}
	var key string
	for _, p := range photos {
		if p.ID == photoID {
			key = p.StorageKey
		}
	}
	if key == "" {
		return "", ErrNotFound
	}
	if len(photos) == 1 {
		return "", ErrLastPhoto
	}

	if _, err := tx.Exec(ctx, `DELETE FROM photos WHERE id = $1 AND user_id = $2`, photoID, userID); err != nil {
		return "", err
	}
	// Compact positions so the first remaining photo becomes the main one.
	if _, err := tx.Exec(ctx, `
		UPDATE photos p SET position = o.rn - 1
		FROM (SELECT id, ROW_NUMBER() OVER (ORDER BY position) AS rn FROM photos WHERE user_id = $1) o
		WHERE p.id = o.id
	`, userID); err != nil {
		return "", err
	}
	return key, tx.Commit(ctx)
}

func (r *PGRepository) Reorder(ctx context.Context, userID string, orderedIDs []string) error {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockUser(ctx, tx, userID); err != nil {
		return err
	}

	photos, err := listPhotos(ctx, tx, userID)
	if err != nil {
		return err
	}
	if len(photos) != len(orderedIDs) {
		return ErrInvalidOrder
	}
	owned := make(map[string]bool, len(photos))
	for _, p := range photos {
		owned[p.ID] = true
	}
	for _, id := range orderedIDs {
		if !owned[id] {
			return ErrInvalidOrder
		}
		delete(owned, id) // also rejects duplicates
	}

	// The (user_id, position) unique constraint is deferred to commit time.
	if _, err := tx.Exec(ctx, `
		UPDATE photos p SET position = o.ord - 1
		FROM unnest($2::uuid[]) WITH ORDINALITY AS o(id, ord)
		WHERE p.id = o.id AND p.user_id = $1
	`, userID, orderedIDs); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
