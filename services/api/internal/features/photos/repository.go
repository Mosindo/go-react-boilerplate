package photos

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRepoNotFound  = errors.New("photo not found")
	ErrRepoLimit     = errors.New("photo limit reached")
	ErrRepoLastPhoto = errors.New("cannot delete last photo")
	ErrRepoMismatch  = errors.New("photo ids do not match")
)

type Repository interface {
	List(ctx context.Context, userID string) ([]StoredPhoto, error)
	Create(ctx context.Context, userID, storageKey string, sizeBytes, width, height int) (StoredPhoto, error)
	Replace(ctx context.Context, userID, photoID, storageKey string, sizeBytes, width, height int) (oldKey string, photo StoredPhoto, err error)
	Delete(ctx context.Context, userID, photoID string) (storageKey string, err error)
	Reorder(ctx context.Context, userID string, orderedIDs []string) error
	GetStorageKey(ctx context.Context, photoID string) (string, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) List(ctx context.Context, userID string) ([]StoredPhoto, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, storage_key, position, width, height, created_at
		FROM photos WHERE user_id = $1 ORDER BY position
	`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanPhoto)
}

func scanPhoto(row pgx.CollectableRow) (StoredPhoto, error) {
	var p StoredPhoto
	err := row.Scan(&p.ID, &p.UserID, &p.StorageKey, &p.Position, &p.Width, &p.Height, &p.CreatedAt)
	return p, err
}

// lockUser serializes photo mutations of one user (position bookkeeping).
func lockUser(ctx context.Context, tx pgx.Tx, userID string) error {
	var id string
	err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrRepoNotFound
	}
	return err
}

func (r *PGRepository) Create(ctx context.Context, userID, storageKey string, sizeBytes, width, height int) (StoredPhoto, error) {
	var photo StoredPhoto
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
			return err
		}
		if count >= MaxPhotos {
			return ErrRepoLimit
		}
		rows, err := tx.Query(ctx, `
			INSERT INTO photos (user_id, storage_key, mime_type, size_bytes, width, height, position)
			VALUES ($1, $2, 'image/jpeg', $3, $4, $5, $6)
			RETURNING id, user_id, storage_key, position, width, height, created_at
		`, userID, storageKey, sizeBytes, width, height, count)
		if err != nil {
			return err
		}
		photo, err = pgx.CollectExactlyOneRow(rows, scanPhoto)
		return err
	})
	return photo, err
}

func (r *PGRepository) Replace(ctx context.Context, userID, photoID, storageKey string, sizeBytes, width, height int) (string, StoredPhoto, error) {
	var oldKey string
	var photo StoredPhoto
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT storage_key FROM photos WHERE id = $1 AND user_id = $2 FOR UPDATE`, photoID, userID).Scan(&oldKey)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrRepoNotFound
		}
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			UPDATE photos SET id = gen_random_uuid(), storage_key = $3, size_bytes = $4, width = $5, height = $6, created_at = NOW()
			WHERE id = $1 AND user_id = $2
			RETURNING id, user_id, storage_key, position, width, height, created_at
		`, photoID, userID, storageKey, sizeBytes, width, height)
		if err != nil {
			return err
		}
		photo, err = pgx.CollectExactlyOneRow(rows, scanPhoto)
		return err
	})
	return oldKey, photo, err
}

func (r *PGRepository) Delete(ctx context.Context, userID, photoID string) (string, error) {
	var key string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `DELETE FROM photos WHERE id = $1 AND user_id = $2 RETURNING storage_key`, photoID, userID).Scan(&key)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrRepoNotFound
		}
		if err != nil {
			return err
		}
		if count <= 1 {
			return ErrRepoLastPhoto
		}
		// Re-pack positions 0..n-1 (the unique constraint is deferred to commit).
		_, err = tx.Exec(ctx, `
			UPDATE photos p SET position = o.rn - 1
			FROM (SELECT id, row_number() OVER (ORDER BY position) AS rn FROM photos WHERE user_id = $1) o
			WHERE p.id = o.id
		`, userID)
		return err
	})
	return key, err
}

func (r *PGRepository) Reorder(ctx context.Context, userID string, orderedIDs []string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		var matching, total int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FILTER (WHERE id = ANY($2::uuid[])), count(*)
			FROM photos WHERE user_id = $1
		`, userID, orderedIDs).Scan(&matching, &total); err != nil {
			return err
		}
		if matching != len(orderedIDs) || total != len(orderedIDs) {
			return ErrRepoMismatch
		}
		_, err := tx.Exec(ctx, `
			UPDATE photos p SET position = o.ord - 1
			FROM unnest($2::uuid[]) WITH ORDINALITY AS o(id, ord)
			WHERE p.id = o.id AND p.user_id = $1
		`, userID, orderedIDs)
		return err
	})
}

func (r *PGRepository) GetStorageKey(ctx context.Context, photoID string) (string, error) {
	var key string
	err := r.db.QueryRow(ctx, `SELECT storage_key FROM photos WHERE id = $1`, photoID).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrRepoNotFound
	}
	return key, err
}
