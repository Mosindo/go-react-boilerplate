package photos

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errRepoNotFound = errors.New("not found")
	errRepoLimit    = errors.New("photo limit reached")
	errRepoMismatch = errors.New("photo ids mismatch")
)

type Repository interface {
	List(ctx context.Context, userID string) ([]storedPhoto, error)
	Add(ctx context.Context, userID, key string, width, height, size int) error
	Replace(ctx context.Context, userID, photoID, key string, width, height, size int) (string, error)
	Delete(ctx context.Context, userID, photoID string) (string, error)
	Reorder(ctx context.Context, userID string, photoIDs []string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

// lockUser serialises photo mutations of one user inside a transaction so the
// position bookkeeping can never race.
func lockUser(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('photos:' || $1::TEXT, 0))`, userID)
	return err
}

func (r *PGRepository) List(ctx context.Context, userID string) ([]storedPhoto, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, storage_key, width, height, position FROM photos WHERE user_id = $1 ORDER BY position
	`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (storedPhoto, error) {
		var p storedPhoto
		var position int16
		err := row.Scan(&p.ID, &p.StorageKey, &p.Width, &p.Height, &position)
		p.Position = int(position)
		return p, err
	})
}

func (r *PGRepository) Add(ctx context.Context, userID, key string, width, height, size int) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
			return err
		}
		if count >= MaxPhotosPerUser {
			return errRepoLimit
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO photos (user_id, position, storage_key, width, height, size_bytes)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, userID, count, key, width, height, size)
		return err
	})
}

func (r *PGRepository) Replace(ctx context.Context, userID, photoID, key string, width, height, size int) (string, error) {
	var oldKey string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT storage_key FROM photos WHERE id = $1 AND user_id = $2 FOR UPDATE
		`, photoID, userID).Scan(&oldKey); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errRepoNotFound
			}
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE photos SET storage_key = $3, width = $4, height = $5, size_bytes = $6, updated_at = NOW()
			WHERE id = $1 AND user_id = $2
		`, photoID, userID, key, width, height, size)
		return err
	})
	return oldKey, err
}

func (r *PGRepository) Delete(ctx context.Context, userID, photoID string) (string, error) {
	var key string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			DELETE FROM photos WHERE id = $1 AND user_id = $2 RETURNING storage_key
		`, photoID, userID).Scan(&key); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errRepoNotFound
			}
			return err
		}
		return compact(ctx, tx, userID)
	})
	return key, err
}

func (r *PGRepository) Reorder(ctx context.Context, userID string, photoIDs []string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		var count, matching int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*), COUNT(*) FILTER (WHERE id = ANY($2::UUID[])) FROM photos WHERE user_id = $1
		`, userID, photoIDs).Scan(&count, &matching); err != nil {
			return err
		}
		if count != len(photoIDs) || matching != len(photoIDs) {
			return errRepoMismatch
		}
		if _, err := tx.Exec(ctx, `SET CONSTRAINTS uq_photos_user_position DEFERRED`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE photos p SET position = o.ord - 1, updated_at = NOW()
			FROM unnest($2::UUID[]) WITH ORDINALITY AS o(id, ord)
			WHERE p.id = o.id AND p.user_id = $1
		`, userID, photoIDs)
		return err
	})
}

func compact(ctx context.Context, tx pgx.Tx, userID string) error {
	if _, err := tx.Exec(ctx, `SET CONSTRAINTS uq_photos_user_position DEFERRED`); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		UPDATE photos p SET position = ranked.rn - 1
		FROM (
			SELECT id, ROW_NUMBER() OVER (ORDER BY position) AS rn FROM photos WHERE user_id = $1
		) ranked
		WHERE p.id = ranked.id AND p.position <> ranked.rn - 1
	`, userID)
	return err
}
