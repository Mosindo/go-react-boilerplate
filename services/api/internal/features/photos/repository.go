package photos

import (
	"context"
	"errors"

	"example.com/api/internal/features/profiles"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrPhotoNotFound = errors.New("photo not found")
	ErrTooManyPhotos = errors.New("photo limit reached")
	ErrInvalidOrder  = errors.New("photo order must list each of your photos exactly once")
)

type Repository interface {
	List(ctx context.Context, userID string) ([]StoredPhoto, error)
	Add(ctx context.Context, userID, key string, width, height, size int) (StoredPhoto, error)
	Replace(ctx context.Context, userID, photoID, key string, width, height, size int) (oldKey string, err error)
	Delete(ctx context.Context, userID, photoID string) (key string, err error)
	Reorder(ctx context.Context, userID string, photoIDs []string) error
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

// lockOwner serialises concurrent photo mutations of the same user.
func lockOwner(ctx context.Context, tx pgx.Tx, userID string) error {
	var id string
	err := tx.QueryRow(ctx, `SELECT user_id FROM profiles WHERE user_id = $1 FOR UPDATE`, userID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPhotoNotFound
	}
	return err
}

func (r *PGRepository) Add(ctx context.Context, userID, key string, width, height, size int) (StoredPhoto, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return StoredPhoto{}, err
	}
	defer tx.Rollback(ctx)
	if err := lockOwner(ctx, tx, userID); err != nil {
		return StoredPhoto{}, err
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return StoredPhoto{}, err
	}
	if count >= profiles.MaxPhotos {
		return StoredPhoto{}, ErrTooManyPhotos
	}
	var p StoredPhoto
	err = tx.QueryRow(ctx, `
		INSERT INTO photos (user_id, storage_key, width, height, size_bytes, position)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, storage_key, width, height, position
	`, userID, key, width, height, size, count).Scan(&p.ID, &p.StorageKey, &p.Width, &p.Height, &p.Position)
	if err != nil {
		return StoredPhoto{}, err
	}
	if _, err := tx.Exec(ctx, `SELECT refresh_profile_completeness($1)`, userID); err != nil {
		return StoredPhoto{}, err
	}
	return p, tx.Commit(ctx)
}

func (r *PGRepository) Replace(ctx context.Context, userID, photoID, key string, width, height, size int) (string, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	if err := lockOwner(ctx, tx, userID); err != nil {
		return "", err
	}
	var oldKey string
	err = tx.QueryRow(ctx, `SELECT storage_key FROM photos WHERE id = $1 AND user_id = $2 FOR UPDATE`, photoID, userID).Scan(&oldKey)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrPhotoNotFound
		}
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE photos SET storage_key = $3, width = $4, height = $5, size_bytes = $6, created_at = NOW()
		WHERE id = $1 AND user_id = $2
	`, photoID, userID, key, width, height, size); err != nil {
		return "", err
	}
	return oldKey, tx.Commit(ctx)
}

func (r *PGRepository) Delete(ctx context.Context, userID, photoID string) (string, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	if err := lockOwner(ctx, tx, userID); err != nil {
		return "", err
	}
	var key string
	err = tx.QueryRow(ctx, `DELETE FROM photos WHERE id = $1 AND user_id = $2 RETURNING storage_key`, photoID, userID).Scan(&key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrPhotoNotFound
		}
		return "", err
	}
	// Keep positions contiguous (0..n-1) so the first photo is always primary.
	if _, err := tx.Exec(ctx, `SET CONSTRAINTS uq_photos_user_position DEFERRED`); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE photos p SET position = o.rn - 1
		FROM (SELECT id, ROW_NUMBER() OVER (ORDER BY position) AS rn FROM photos WHERE user_id = $1) o
		WHERE p.id = o.id AND p.position <> o.rn - 1
	`, userID); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `SELECT refresh_profile_completeness($1)`, userID); err != nil {
		return "", err
	}
	return key, tx.Commit(ctx)
}

func (r *PGRepository) Reorder(ctx context.Context, userID string, photoIDs []string) error {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := lockOwner(ctx, tx, userID); err != nil {
		return err
	}
	current, err := listPhotos(ctx, tx, userID)
	if err != nil {
		return err
	}
	if len(current) != len(photoIDs) {
		return ErrInvalidOrder
	}
	owned := make(map[string]bool, len(current))
	for _, p := range current {
		owned[p.ID] = true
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
		UPDATE photos p SET position = o.ord - 1
		FROM unnest($2::uuid[]) WITH ORDINALITY AS o(id, ord)
		WHERE p.id = o.id AND p.user_id = $1
	`, userID, photoIDs); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
