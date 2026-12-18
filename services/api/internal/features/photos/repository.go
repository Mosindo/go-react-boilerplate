package photos

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrPhotoNotFound   = errors.New("photo not found")
	ErrTooManyPhotos   = errors.New("a profile can hold up to 6 photos")
	ErrInvalidOrder    = errors.New("photo order must list each of your photos exactly once")
	ErrProfileRequired = errors.New("create your profile before adding photos")
)

type Repository interface {
	ListByUser(ctx context.Context, userID string) ([]storedPhoto, error)
	Get(ctx context.Context, photoID string) (storedPhoto, error)
	Create(ctx context.Context, p storedPhoto) (storedPhoto, error)
	Replace(ctx context.Context, userID, photoID string, p storedPhoto) (oldKey string, updated storedPhoto, err error)
	Delete(ctx context.Context, userID, photoID string) (storageKey string, err error)
	Reorder(ctx context.Context, userID string, orderedIDs []string) error
	StorageKeysForUser(ctx context.Context, userID string) ([]string, error)
}

type PGRepository struct {
	dbPool *pgxpool.Pool
}

func NewPGRepository(dbPool *pgxpool.Pool) *PGRepository {
	return &PGRepository{dbPool: dbPool}
}

const photoColumns = `id, user_id, storage_key, mime_type, size_bytes, width, height, position, created_at`

func scanPhoto(row pgx.Row) (storedPhoto, error) {
	var p storedPhoto
	err := row.Scan(&p.ID, &p.UserID, &p.StorageKey, &p.MimeType, &p.SizeBytes, &p.Width, &p.Height, &p.Position, &p.CreatedAt)
	return p, err
}

func (r *PGRepository) ListByUser(ctx context.Context, userID string) ([]storedPhoto, error) {
	rows, err := r.dbPool.Query(ctx, `SELECT `+photoColumns+` FROM photos WHERE user_id = $1 ORDER BY position`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]storedPhoto, 0, MaxPhotos)
	for rows.Next() {
		p, err := scanPhoto(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *PGRepository) Get(ctx context.Context, photoID string) (storedPhoto, error) {
	p, err := scanPhoto(r.dbPool.QueryRow(ctx, `SELECT `+photoColumns+` FROM photos WHERE id = $1`, photoID))
	if errors.Is(err, pgx.ErrNoRows) {
		return storedPhoto{}, ErrPhotoNotFound
	}
	return p, err
}

// Create appends a photo at the next free position; the 6-photo cap cannot be
// bypassed by parallel uploads.
func (r *PGRepository) Create(ctx context.Context, p storedPhoto) (storedPhoto, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return storedPhoto{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Locking the profile row serializes concurrent uploads of the same user.
	var locked int
	err = tx.QueryRow(ctx, `SELECT 1 FROM profiles WHERE user_id = $1 FOR UPDATE`, p.UserID).Scan(&locked)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedPhoto{}, ErrProfileRequired
	}
	if err != nil {
		return storedPhoto{}, err
	}

	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE user_id = $1`, p.UserID).Scan(&count); err != nil {
		return storedPhoto{}, err
	}
	if count >= MaxPhotos {
		return storedPhoto{}, ErrTooManyPhotos
	}

	created, err := scanPhoto(tx.QueryRow(ctx, `
		INSERT INTO photos (user_id, storage_key, mime_type, size_bytes, width, height, position)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING `+photoColumns,
		p.UserID, p.StorageKey, p.MimeType, p.SizeBytes, p.Width, p.Height, count))
	if err != nil {
		return storedPhoto{}, err
	}
	return created, tx.Commit(ctx)
}

func (r *PGRepository) Replace(ctx context.Context, userID, photoID string, p storedPhoto) (string, storedPhoto, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return "", storedPhoto{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldKey string
	err = tx.QueryRow(ctx, `SELECT storage_key FROM photos WHERE id = $1 AND user_id = $2 FOR UPDATE`, photoID, userID).Scan(&oldKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", storedPhoto{}, ErrPhotoNotFound
	}
	if err != nil {
		return "", storedPhoto{}, err
	}
	updated, err := scanPhoto(tx.QueryRow(ctx, `
		UPDATE photos
		SET storage_key = $3, mime_type = $4, size_bytes = $5, width = $6, height = $7, created_at = NOW()
		WHERE id = $1 AND user_id = $2
		RETURNING `+photoColumns,
		photoID, userID, p.StorageKey, p.MimeType, p.SizeBytes, p.Width, p.Height))
	if err != nil {
		return "", storedPhoto{}, err
	}
	return oldKey, updated, tx.Commit(ctx)
}

// Delete removes a photo and compacts positions so the first one stays primary.
func (r *PGRepository) Delete(ctx context.Context, userID, photoID string) (string, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var key string
	err = tx.QueryRow(ctx, `DELETE FROM photos WHERE id = $1 AND user_id = $2 RETURNING storage_key`, photoID, userID).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrPhotoNotFound
	}
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `SET CONSTRAINTS uq_photos_user_position DEFERRED`); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE photos p
		SET position = ordered.new_position
		FROM (
			SELECT id, (ROW_NUMBER() OVER (ORDER BY position) - 1)::smallint AS new_position
			FROM photos
			WHERE user_id = $1
		) ordered
		WHERE p.id = ordered.id AND p.position <> ordered.new_position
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

	var current []string
	rows, err := tx.Query(ctx, `SELECT id FROM photos WHERE user_id = $1 FOR UPDATE`, userID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		current = append(current, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if !samePhotoSet(current, orderedIDs) {
		return ErrInvalidOrder
	}

	if _, err := tx.Exec(ctx, `SET CONSTRAINTS uq_photos_user_position DEFERRED`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE photos p
		SET position = (o.ordinality - 1)::smallint
		FROM unnest($2::uuid[]) WITH ORDINALITY AS o(id, ordinality)
		WHERE p.id = o.id AND p.user_id = $1
	`, userID, orderedIDs); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepository) StorageKeysForUser(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.dbPool.Query(ctx, `SELECT storage_key FROM photos WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var keys []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, rows.Err()
}

func samePhotoSet(current, requested []string) bool {
	if len(current) != len(requested) {
		return false
	}
	want := make(map[string]int, len(current))
	for _, id := range current {
		want[id]++
	}
	for _, id := range requested {
		if want[id] == 0 {
			return false
		}
		want[id]--
	}
	return true
}
