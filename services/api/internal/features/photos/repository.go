package photos

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrPhotoNotFound = errors.New("photo not found")
	ErrPhotoLimit    = errors.New("photo limit reached")
	ErrInvalidOrder  = errors.New("photo order must list each photo exactly once")
)

type Repository interface {
	ListByUsers(ctx context.Context, userIDs []string) (map[string][]StoredPhoto, error)
	Insert(ctx context.Context, userID, storageKey string, width, height, size int) (StoredPhoto, error)
	Replace(ctx context.Context, userID, photoID, storageKey string, width, height, size int) (StoredPhoto, string, error)
	Delete(ctx context.Context, userID, photoID string) (string, error)
	Reorder(ctx context.Context, userID string, photoIDs []string) error
	StorageKey(ctx context.Context, photoID string) (string, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

const photoColumns = `id, user_id, storage_key, position, width, height, created_at`

func scanPhoto(row pgx.Row) (StoredPhoto, error) {
	var p StoredPhoto
	err := row.Scan(&p.ID, &p.UserID, &p.StorageKey, &p.Position, &p.Width, &p.Height, &p.CreatedAt)
	return p, err
}

// ListByUsers loads the photos of several users in a single query (no N+1).
func (r *PGRepository) ListByUsers(ctx context.Context, userIDs []string) (map[string][]StoredPhoto, error) {
	result := make(map[string][]StoredPhoto, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	rows, err := r.dbPool.Query(ctx, `
		SELECT `+photoColumns+` FROM photos
		WHERE user_id = ANY($1::uuid[])
		ORDER BY user_id, position
	`, userIDs)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (StoredPhoto, error) { return scanPhoto(row) })
	if err != nil {
		return nil, err
	}
	for _, p := range list {
		result[p.UserID] = append(result[p.UserID], p)
	}
	return result, nil
}

// lockUser serializes photo mutations of one user so the position and limit
// invariants hold under concurrent uploads.
func lockUser(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('photos:' || $1))`, userID)
	return err
}

func (r *PGRepository) Insert(ctx context.Context, userID, storageKey string, width, height, size int) (StoredPhoto, error) {
	var photo StoredPhoto
	err := pgx.BeginFunc(ctx, r.dbPool, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
			return err
		}
		if count >= MaxPhotos {
			return ErrPhotoLimit
		}
		var err error
		photo, err = scanPhoto(tx.QueryRow(ctx, `
			INSERT INTO photos (user_id, storage_key, position, width, height, size_bytes)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING `+photoColumns, userID, storageKey, count, width, height, size))
		return err
	})
	return photo, err
}

func (r *PGRepository) Replace(ctx context.Context, userID, photoID, storageKey string, width, height, size int) (StoredPhoto, string, error) {
	var photo StoredPhoto
	var oldKey string
	err := pgx.BeginFunc(ctx, r.dbPool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT storage_key FROM photos WHERE id = $1 AND user_id = $2 FOR UPDATE
		`, photoID, userID).Scan(&oldKey); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrPhotoNotFound
			}
			return err
		}
		var err error
		photo, err = scanPhoto(tx.QueryRow(ctx, `
			UPDATE photos
			SET storage_key = $3, width = $4, height = $5, size_bytes = $6, updated_at = NOW()
			WHERE id = $1 AND user_id = $2
			RETURNING `+photoColumns, photoID, userID, storageKey, width, height, size))
		return err
	})
	return photo, oldKey, err
}

func (r *PGRepository) Delete(ctx context.Context, userID, photoID string) (string, error) {
	var key string
	err := pgx.BeginFunc(ctx, r.dbPool, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		var position int
		if err := tx.QueryRow(ctx, `
			DELETE FROM photos WHERE id = $1 AND user_id = $2 RETURNING storage_key, position
		`, photoID, userID).Scan(&key, &position); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrPhotoNotFound
			}
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE photos SET position = position - 1 WHERE user_id = $1 AND position > $2
		`, userID, position)
		return err
	})
	return key, err
}

func (r *PGRepository) Reorder(ctx context.Context, userID string, photoIDs []string) error {
	return pgx.BeginFunc(ctx, r.dbPool, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE photos p
			SET position = o.ord - 1, updated_at = NOW()
			FROM unnest($2::uuid[]) WITH ORDINALITY AS o(id, ord)
			WHERE p.id = o.id AND p.user_id = $1
		`, userID, photoIDs)
		if err != nil {
			return err
		}
		var total int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&total); err != nil {
			return err
		}
		if int(tag.RowsAffected()) != len(photoIDs) || total != len(photoIDs) {
			return ErrInvalidOrder
		}
		return nil
	})
}

func (r *PGRepository) StorageKey(ctx context.Context, photoID string) (string, error) {
	var key string
	err := r.dbPool.QueryRow(ctx, `SELECT storage_key FROM photos WHERE id = $1`, photoID).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrPhotoNotFound
	}
	return key, err
}
