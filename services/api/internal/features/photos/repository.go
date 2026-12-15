package photos

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	// CanAdd is a cheap pre-check (profile exists, below the cap) done before
	// decoding an upload. Add re-checks it under lock.
	CanAdd(ctx context.Context, userID string) error
	List(ctx context.Context, userID string) ([]Photo, error)
	Add(ctx context.Context, userID string, p NewPhoto) (Photo, error)
	Replace(ctx context.Context, userID, photoID string, p NewPhoto) (oldKey string, err error)
	Delete(ctx context.Context, userID, photoID string) (storageKey string, err error)
	Reorder(ctx context.Context, userID string, photoIDs []string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) CanAdd(ctx context.Context, userID string) error {
	var hasProfile bool
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM profiles WHERE user_id = $1),
		       (SELECT COUNT(*) FROM photos WHERE user_id = $1)
	`, userID).Scan(&hasProfile, &count)
	if err != nil {
		return err
	}
	if !hasProfile {
		return ErrProfileRequired
	}
	if count >= MaxPhotos {
		return ErrTooManyPhotos
	}
	return nil
}

func (r *PGRepository) List(ctx context.Context, userID string) ([]Photo, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, storage_key, position, width, height
		FROM photos WHERE user_id = $1 ORDER BY position
	`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Photo, error) {
		var p Photo
		err := row.Scan(&p.ID, &p.StorageKey, &p.Position, &p.Width, &p.Height)
		return p, err
	})
}

// lockProfile serializes photo mutations of one user and checks the profile
// exists.
func lockProfile(ctx context.Context, tx pgx.Tx, userID string) error {
	var one int
	err := tx.QueryRow(ctx, `SELECT 1 FROM profiles WHERE user_id = $1 FOR UPDATE`, userID).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrProfileRequired
	}
	return err
}

func (r *PGRepository) Add(ctx context.Context, userID string, np NewPhoto) (Photo, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Photo{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockProfile(ctx, tx, userID); err != nil {
		return Photo{}, err
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return Photo{}, err
	}
	if count >= MaxPhotos {
		return Photo{}, ErrTooManyPhotos
	}
	p := Photo{StorageKey: np.StorageKey, Position: count, Width: np.Width, Height: np.Height}
	err = tx.QueryRow(ctx, `
		INSERT INTO photos (user_id, position, storage_key, mime_type, width, height, size_bytes)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, userID, count, np.StorageKey, np.Mime, np.Width, np.Height, np.SizeBytes).Scan(&p.ID)
	if err != nil {
		return Photo{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE profiles SET updated_at = NOW() WHERE user_id = $1`, userID); err != nil {
		return Photo{}, err
	}
	return p, tx.Commit(ctx)
}

func (r *PGRepository) Replace(ctx context.Context, userID, photoID string, np NewPhoto) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var oldKey string
	err = tx.QueryRow(ctx, `SELECT storage_key FROM photos WHERE id = $1 AND user_id = $2 FOR UPDATE`, photoID, userID).Scan(&oldKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrPhotoNotFound
	}
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `
		UPDATE photos SET storage_key = $3, mime_type = $4, width = $5, height = $6, size_bytes = $7, created_at = NOW()
		WHERE id = $1 AND user_id = $2
	`, photoID, userID, np.StorageKey, np.Mime, np.Width, np.Height, np.SizeBytes)
	if err != nil {
		return "", err
	}
	return oldKey, tx.Commit(ctx)
}

func (r *PGRepository) Delete(ctx context.Context, userID, photoID string) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockProfile(ctx, tx, userID); err != nil {
		if errors.Is(err, ErrProfileRequired) {
			return "", ErrPhotoNotFound
		}
		return "", err
	}
	var key string
	var position int
	err = tx.QueryRow(ctx, `
		DELETE FROM photos WHERE id = $1 AND user_id = $2
		RETURNING storage_key, position
	`, photoID, userID).Scan(&key, &position)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrPhotoNotFound
	}
	if err != nil {
		return "", err
	}
	// Keep positions contiguous so position 0 is always the main photo.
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
	if err := lockProfile(ctx, tx, userID); err != nil {
		return err
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return err
	}
	if count != len(photoIDs) {
		return ErrInvalidOrder
	}
	tag, err := tx.Exec(ctx, `
		UPDATE photos p SET position = v.ord - 1
		FROM unnest($2::uuid[]) WITH ORDINALITY AS v(id, ord)
		WHERE p.id = v.id AND p.user_id = $1
	`, userID, photoIDs)
	if err != nil {
		return err
	}
	if int(tag.RowsAffected()) != count {
		return ErrInvalidOrder
	}
	return tx.Commit(ctx)
}
