package photos

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errRepoNotFound    = errors.New("photos: not found")
	errRepoLimit       = errors.New("photos: limit reached")
	errRepoNoProfile   = errors.New("photos: profile required")
	errRepoBadOrdering = errors.New("photos: ordering must list every photo exactly once")
)

type Repository interface {
	List(ctx context.Context, userID string) ([]storedPhoto, error)
	Insert(ctx context.Context, userID string, p newPhoto, maxPhotos int) error
	Replace(ctx context.Context, userID, photoID string, p newPhoto) (oldKey string, err error)
	Delete(ctx context.Context, userID, photoID string) (key string, err error)
	Reorder(ctx context.Context, userID string, ids []string) error
	StorageKey(ctx context.Context, photoID string) (string, error)
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) List(ctx context.Context, userID string) ([]storedPhoto, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, storage_key, position, width, height
		FROM photos WHERE user_id = $1 ORDER BY position
	`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (storedPhoto, error) {
		var p storedPhoto
		err := row.Scan(&p.ID, &p.StorageKey, &p.Position, &p.Width, &p.Height)
		return p, err
	})
}

// lockProfile serializes photo mutations of a user and checks the profile.
func lockProfile(ctx context.Context, tx pgx.Tx, userID string) error {
	var one int
	err := tx.QueryRow(ctx, `SELECT 1 FROM profiles WHERE user_id = $1 FOR UPDATE`, userID).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return errRepoNoProfile
	}
	return err
}

func (r *PGRepository) Insert(ctx context.Context, userID string, p newPhoto, maxPhotos int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := lockProfile(ctx, tx, userID); err != nil {
		return err
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return err
	}
	if count >= maxPhotos {
		return errRepoLimit
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO photos (user_id, storage_key, mime_type, size_bytes, width, height, position)
		VALUES ($1, $2, 'image/jpeg', $3, $4, $5, $6)
	`, userID, p.StorageKey, p.SizeBytes, p.Width, p.Height, count); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Replace swaps the file of a photo in place. The photo gets a new id, hence
// a new URL: served images are cached as immutable, so reusing the old URL
// would keep showing the previous picture.
func (r *PGRepository) Replace(ctx context.Context, userID, photoID string, p newPhoto) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	if err := lockProfile(ctx, tx, userID); err != nil {
		return "", err
	}
	var oldKey string
	err = tx.QueryRow(ctx, `SELECT storage_key FROM photos WHERE id = $1 AND user_id = $2 FOR UPDATE`, photoID, userID).Scan(&oldKey)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errRepoNotFound
		}
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE photos SET id = gen_random_uuid(), storage_key = $3, size_bytes = $4, width = $5, height = $6, created_at = NOW()
		WHERE id = $1 AND user_id = $2
	`, photoID, userID, p.StorageKey, p.SizeBytes, p.Width, p.Height); err != nil {
		return "", err
	}
	return oldKey, tx.Commit(ctx)
}

// Delete removes a photo and closes the gap so positions stay contiguous
// (the photo at position 0 is always the primary one).
func (r *PGRepository) Delete(ctx context.Context, userID, photoID string) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	if err := lockProfile(ctx, tx, userID); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `SET CONSTRAINTS photos_user_position_key DEFERRED`); err != nil {
		return "", err
	}
	var key string
	var position int
	err = tx.QueryRow(ctx, `
		DELETE FROM photos WHERE id = $1 AND user_id = $2 RETURNING storage_key, position
	`, photoID, userID).Scan(&key, &position)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errRepoNotFound
		}
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE photos SET position = position - 1 WHERE user_id = $1 AND position > $2
	`, userID, position); err != nil {
		return "", err
	}
	return key, tx.Commit(ctx)
}

func (r *PGRepository) Reorder(ctx context.Context, userID string, ids []string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := lockProfile(ctx, tx, userID); err != nil {
		return err
	}
	var matching, total int
	if err := tx.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE id = ANY($2::uuid[])), count(*)
		FROM photos WHERE user_id = $1
	`, userID, ids).Scan(&matching, &total); err != nil {
		return err
	}
	if matching != len(ids) || total != len(ids) {
		return errRepoBadOrdering
	}
	if _, err := tx.Exec(ctx, `SET CONSTRAINTS photos_user_position_key DEFERRED`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE photos p SET position = o.idx - 1
		FROM unnest($2::uuid[]) WITH ORDINALITY AS o(id, idx)
		WHERE p.id = o.id AND p.user_id = $1
	`, userID, ids); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) StorageKey(ctx context.Context, photoID string) (string, error) {
	var key string
	err := r.db.QueryRow(ctx, `SELECT storage_key FROM photos WHERE id = $1`, photoID).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errRepoNotFound
	}
	return key, err
}
