package photos

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"time"

	"example.com/api/internal/features/profiles"
	apperrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/storage"
)

var (
	ErrPhotoNotFound    = apperrors.NotFound("photo_not_found", "photo not found")
	ErrPhotoLimit       = apperrors.Conflict("photo_limit", "you can upload up to 6 photos")
	ErrUnsupportedImage = apperrors.New(415, "unsupported_image", "only JPEG, PNG and WebP images are accepted")
	ErrImageTooSmall    = apperrors.BadRequest("image_too_small", "photos must be at least 200x200 pixels")
	ErrImageTooLarge    = apperrors.New(413, "image_too_large", "photo is too large")
	ErrCorruptImage     = apperrors.BadRequest("corrupt_image", "the file is not a valid image")
	ErrReorderMismatch  = apperrors.BadRequest("invalid_order", "the order must list each of your photos exactly once")
	ErrInvalidSignature = apperrors.Forbidden("invalid_signature", "link expired")
)

type Service struct {
	repo    Repository
	store   storage.Storage
	signer  *storage.URLSigner
	process func([]byte) (processedImage, error)
	now     func() time.Time
}

func NewService(repo Repository, store storage.Storage, signer *storage.URLSigner) *Service {
	return &Service{repo: repo, store: store, signer: signer, process: processImage, now: time.Now}
}

func (s *Service) List(ctx context.Context, userID string) ([]profiles.Photo, error) {
	stored, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := make([]profiles.Photo, 0, len(stored))
	for _, p := range stored {
		out = append(out, profiles.Photo{ID: p.ID, URL: s.signer.PhotoURL(p.ID, now), Position: p.Position, Width: p.Width, Height: p.Height})
	}
	return out, nil
}

func (s *Service) Upload(ctx context.Context, userID string, raw []byte) ([]profiles.Photo, error) {
	img, key, err := s.storeProcessed(ctx, userID, raw)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.Insert(ctx, userID, key, img.Width, img.Height, len(img.Data), profiles.MaxPhotos); err != nil {
		s.deleteQuietly(key)
		if errors.Is(err, errRepoLimit) {
			return nil, ErrPhotoLimit
		}
		return nil, err
	}
	return s.List(ctx, userID)
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, raw []byte) ([]profiles.Photo, error) {
	img, key, err := s.storeProcessed(ctx, userID, raw)
	if err != nil {
		return nil, err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, key, img.Width, img.Height, len(img.Data))
	if err != nil {
		s.deleteQuietly(key)
		if errors.Is(err, errRepoNotFound) {
			return nil, ErrPhotoNotFound
		}
		return nil, err
	}
	s.deleteQuietly(oldKey)
	return s.List(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) ([]profiles.Photo, error) {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return nil, ErrPhotoNotFound
		}
		return nil, err
	}
	s.deleteQuietly(key)
	return s.List(ctx, userID)
}

func (s *Service) Reorder(ctx context.Context, userID string, ids []string) ([]profiles.Photo, error) {
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			return nil, ErrReorderMismatch
		}
		seen[id] = true
	}
	if err := s.repo.Reorder(ctx, userID, ids); err != nil {
		if errors.Is(err, errRepoMismatched) {
			return nil, ErrReorderMismatch
		}
		return nil, err
	}
	return s.List(ctx, userID)
}

// Open verifies a signed media URL and returns the file content.
func (s *Service) Open(ctx context.Context, photoID string, exp int64, sig string) (io.ReadSeekCloser, time.Time, error) {
	now := s.now()
	if !s.signer.Verify(photoID, exp, sig, now) {
		return nil, time.Time{}, ErrInvalidSignature
	}
	key, err := s.repo.StorageKey(ctx, photoID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return nil, time.Time{}, ErrPhotoNotFound
		}
		return nil, time.Time{}, err
	}
	f, err := s.store.Open(ctx, key)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil, time.Time{}, ErrPhotoNotFound
		}
		return nil, time.Time{}, err
	}
	return f, time.Unix(exp, 0), nil
}

// CollectUserMedia and PurgeMedia implement the media half of auth.AccountCleaner.
func (s *Service) CollectUserMedia(ctx context.Context, userID string) ([]string, error) {
	return s.repo.KeysForUser(ctx, userID)
}

func (s *Service) PurgeMedia(ctx context.Context, keys []string) {
	for _, k := range keys {
		if err := s.store.Delete(ctx, k); err != nil {
			log.Printf(`{"event":"media_purge_failed","key":%q,"error":%q}`, k, err.Error())
		}
	}
}

func (s *Service) storeProcessed(ctx context.Context, userID string, raw []byte) (processedImage, string, error) {
	img, err := s.process(raw)
	if err != nil {
		switch {
		case errors.Is(err, errUnsupportedType):
			return processedImage{}, "", ErrUnsupportedImage
		case errors.Is(err, errTooSmall):
			return processedImage{}, "", ErrImageTooSmall
		case errors.Is(err, errTooLarge):
			return processedImage{}, "", ErrImageTooLarge
		case errors.Is(err, errCorrupt):
			return processedImage{}, "", ErrCorruptImage
		}
		return processedImage{}, "", err
	}
	key, err := newKey(userID)
	if err != nil {
		return processedImage{}, "", err
	}
	if err := s.store.Put(ctx, key, bytes.NewReader(img.Data)); err != nil {
		return processedImage{}, "", err
	}
	return img, key, nil
}

func (s *Service) deleteQuietly(key string) {
	if err := s.store.Delete(context.Background(), key); err != nil {
		log.Printf(`{"event":"media_delete_failed","key":%q,"error":%q}`, key, err.Error())
	}
}

// Keys are random and unrelated to client input, so uploads cannot target paths.
func newKey(userID string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "photos/" + userID + "/" + hex.EncodeToString(buf) + ".jpg", nil
}
