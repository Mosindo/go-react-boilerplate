package photos

import (
	"context"
	"errors"

	"example.com/api/internal/platform/media"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrPhotoNotFound = errors.New("photo not found")
	ErrTooManyPhotos = errors.New("a profile can have at most 6 photos")
	ErrLastPhoto     = errors.New("a profile must keep at least one photo; replace it instead")
	ErrInvalidOrder  = errors.New("photo order must list each of your photos exactly once")
)

type Repository interface {
	List(ctx context.Context, userID string) ([]StoredPhoto, error)
	Insert(ctx context.Context, userID string, processed media.Processed, storageKey string) (StoredPhoto, error)
	Replace(ctx context.Context, userID, photoID string, processed media.Processed, storageKey string) (oldKey string, err error)
	Delete(ctx context.Context, userID, photoID string) (storageKey string, err error)
	Reorder(ctx context.Context, userID string, photoIDs []string) error
	StorageKey(ctx context.Context, photoID string) (string, error)
	StorageKeysByUser(ctx context.Context, userID string) ([]string, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) List(ctx context.Context, userID string) ([]StoredPhoto, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, position, storage_key, width, height
		FROM photos WHERE user_id = $1 ORDER BY position
	`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanPhoto)
}

func scanPhoto(row pgx.CollectableRow) (StoredPhoto, error) {
	var p StoredPhoto
	err := row.Scan(&p.ID, &p.UserID, &p.Position, &p.StorageKey, &p.Width, &p.Height)
	return p, err
}

// lockUser serialises photo mutations of one user (count + position checks).
func lockUser(ctx context.Context, tx pgx.Tx, userID string) error {
	var id string
	err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPhotoNotFound
	}
	return err
}

func (r *PGRepository) Insert(ctx context.Context, userID string, processed media.Processed, storageKey string) (StoredPhoto, error) {
	tx, err := r.db.Begin(ctx)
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
	if count >= MaxPhotos {
		return StoredPhoto{}, ErrTooManyPhotos
	}

	var p StoredPhoto
	err = tx.QueryRow(ctx, `
		INSERT INTO photos (user_id, position, storage_key, mime_type, size_bytes, width, height)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, user_id, position, storage_key, width, height
	`, userID, count, storageKey, media.OutputMimeType, len(processed.Data), processed.Width, processed.Height).
		Scan(&p.ID, &p.UserID, &p.Position, &p.StorageKey, &p.Width, &p.Height)
	if err != nil {
		return StoredPhoto{}, err
	}
	return p, tx.Commit(ctx)
}

func (r *PGRepository) Replace(ctx context.Context, userID, photoID string, processed media.Processed, storageKey string) (string, error) {
	var oldKey string
	err := r.db.QueryRow(ctx, `
		WITH old AS (SELECT storage_key FROM photos WHERE id = $1 AND user_id = $2 FOR UPDATE)
		UPDATE photos p
		SET storage_key = $3, size_bytes = $4, width = $5, height = $6, mime_type = $7, created_at = NOW()
		FROM old
		WHERE p.id = $1 AND p.user_id = $2
		RETURNING old.storage_key
	`, photoID, userID, storageKey, len(processed.Data), processed.Width, processed.Height, media.OutputMimeType).Scan(&oldKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrPhotoNotFound
	}
	return oldKey, err
}

func (r *PGRepository) Delete(ctx context.Context, userID, photoID string) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockUser(ctx, tx, userID); err != nil {
		return "", err
	}

	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return "", err
	}
	var key string
	var position int
	err = tx.QueryRow(ctx, `SELECT storage_key, position FROM photos WHERE id = $1 AND user_id = $2`, photoID, userID).Scan(&key, &position)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrPhotoNotFound
	}
	if err != nil {
		return "", err
	}
	if count <= 1 {
		return "", ErrLastPhoto
	}
	if _, err := tx.Exec(ctx, `DELETE FROM photos WHERE id = $1`, photoID); err != nil {
		return "", err
	}
	// Keep positions contiguous (0..n-1); the unique constraint is deferred.
	if _, err := tx.Exec(ctx, `UPDATE photos SET position = position - 1 WHERE user_id = $1 AND position > $2`, userID, position); err != nil {
		return "", err
	}
	return key, tx.Commit(ctx)
}

func (r *PGRepository) Reorder(ctx context.Context, userID string, photoIDs []string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockUser(ctx, tx, userID); err != nil {
		return err
	}

	rows, err := tx.Query(ctx, `SELECT id FROM photos WHERE user_id = $1`, userID)
	if err != nil {
		return err
	}
	existing, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	if len(existing) != len(photoIDs) {
		return ErrInvalidOrder
	}
	owned := make(map[string]bool, len(existing))
	for _, id := range existing {
		owned[id] = true
	}
	seen := make(map[string]bool, len(photoIDs))
	for _, id := range photoIDs {
		if !owned[id] || seen[id] {
			return ErrInvalidOrder
		}
		seen[id] = true
	}

	if _, err := tx.Exec(ctx, `
		UPDATE photos p SET position = o.ord - 1
		FROM unnest($2::uuid[]) WITH ORDINALITY AS o(id, ord)
		WHERE p.id = o.id AND p.user_id = $1
	`, userID, photoIDs); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) StorageKey(ctx context.Context, photoID string) (string, error) {
	var key string
	err := r.db.QueryRow(ctx, `SELECT storage_key FROM photos WHERE id = $1`, photoID).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrPhotoNotFound
	}
	return key, err
}

func (r *PGRepository) StorageKeysByUser(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.db.Query(ctx, `SELECT storage_key FROM photos WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
