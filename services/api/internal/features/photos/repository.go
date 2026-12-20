package photos

import (
	"context"
	"errors"

	"example.com/api/internal/features/profiles"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound     = errors.New("photo not found")
	ErrLimitReached = errors.New("photo limit reached")
	ErrInvalidOrder = errors.New("invalid photo order")
)

type NewPhoto struct {
	StorageKey string
	Width      int
	Height     int
	SizeBytes  int
}

type Repository interface {
	List(ctx context.Context, userID string) ([]StoredPhoto, error)
	Add(ctx context.Context, userID string, p NewPhoto, max int) (StoredPhoto, error)
	Replace(ctx context.Context, userID, photoID string, p NewPhoto) (StoredPhoto, string, error)
	Delete(ctx context.Context, userID, photoID string) (string, error)
	Reorder(ctx context.Context, userID string, photoIDs []string) error
}

type PGRepository struct {
	db *pgxpool.Pool
}

func NewPGRepository(db *pgxpool.Pool) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) List(ctx context.Context, userID string) ([]StoredPhoto, error) {
	byUser, err := profiles.ListUserPhotos(ctx, r.db, []string{userID})
	if err != nil {
		return nil, err
	}
	return byUser[userID], nil
}

// lockUser serialises photo mutations for one user.
func lockUser(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('photos:' || $1::text, 0))`, userID)
	return err
}

func (r *PGRepository) Add(ctx context.Context, userID string, p NewPhoto, max int) (StoredPhoto, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return StoredPhoto{}, err
	}
	defer tx.Rollback(ctx)
	if err := lockUser(ctx, tx, userID); err != nil {
		return StoredPhoto{}, err
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return StoredPhoto{}, err
	}
	if count >= max {
		return StoredPhoto{}, ErrLimitReached
	}
	out := StoredPhoto{UserID: userID, StorageKey: p.StorageKey, Position: count, Width: p.Width, Height: p.Height}
	err = tx.QueryRow(ctx, `
		INSERT INTO photos (user_id, storage_key, position, width, height, size_bytes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, userID, p.StorageKey, count, p.Width, p.Height, p.SizeBytes).Scan(&out.ID)
	if err != nil {
		return StoredPhoto{}, err
	}
	return out, tx.Commit(ctx)
}

func (r *PGRepository) Replace(ctx context.Context, userID, photoID string, p NewPhoto) (StoredPhoto, string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return StoredPhoto{}, "", err
	}
	defer tx.Rollback(ctx)
	if err := lockUser(ctx, tx, userID); err != nil {
		return StoredPhoto{}, "", err
	}
	var oldKey string
	var pos int16
	err = tx.QueryRow(ctx, `SELECT storage_key, position FROM photos WHERE id = $1 AND user_id = $2`, photoID, userID).Scan(&oldKey, &pos)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredPhoto{}, "", ErrNotFound
	}
	if err != nil {
		return StoredPhoto{}, "", err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE photos SET storage_key = $3, width = $4, height = $5, size_bytes = $6, created_at = NOW()
		WHERE id = $1 AND user_id = $2
	`, photoID, userID, p.StorageKey, p.Width, p.Height, p.SizeBytes); err != nil {
		return StoredPhoto{}, "", err
	}
	out := StoredPhoto{ID: photoID, UserID: userID, StorageKey: p.StorageKey, Position: int(pos), Width: p.Width, Height: p.Height}
	return out, oldKey, tx.Commit(ctx)
}

func (r *PGRepository) Delete(ctx context.Context, userID, photoID string) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	if err := lockUser(ctx, tx, userID); err != nil {
		return "", err
	}
	var key string
	var pos int16
	err = tx.QueryRow(ctx, `DELETE FROM photos WHERE id = $1 AND user_id = $2 RETURNING storage_key, position`, photoID, userID).Scan(&key, &pos)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	// Close the gap so positions stay contiguous (0 is always the main photo).
	if _, err := tx.Exec(ctx, `SET CONSTRAINTS uq_photos_user_position DEFERRED`); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `UPDATE photos SET position = position - 1 WHERE user_id = $1 AND position > $2`, userID, pos); err != nil {
		return "", err
	}
	return key, tx.Commit(ctx)
}

func (r *PGRepository) Reorder(ctx context.Context, userID string, photoIDs []string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := lockUser(ctx, tx, userID); err != nil {
		return err
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return err
	}
	if count != len(photoIDs) {
		return ErrInvalidOrder
	}
	if _, err := tx.Exec(ctx, `SET CONSTRAINTS uq_photos_user_position DEFERRED`); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE photos p
		SET position = o.ord - 1
		FROM unnest($2::uuid[]) WITH ORDINALITY AS o(id, ord)
		WHERE p.id = o.id AND p.user_id = $1
	`, userID, photoIDs)
	if err != nil {
		return err
	}
	if int(tag.RowsAffected()) != count {
		return ErrInvalidOrder
	}
	return tx.Commit(ctx)
}
