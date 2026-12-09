package photos

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"strings"

	"example.com/api/internal/features/profiles"
	apperr "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/storage"
)

var (
	ErrPhotoNotFound = apperr.NotFound("photo_not_found", "photo introuvable")
	ErrTooManyPhotos = apperr.Conflict("too_many_photos", "6 photos maximum")
	ErrInvalidOrder  = apperr.BadRequest("invalid_order", "l'ordre doit contenir toutes vos photos")
	ErrDuplicateIDs  = apperr.BadRequest("invalid_order", "photos en double")
)

type Store interface {
	Put(key string, data []byte) error
	Path(key string) (string, error)
	Delete(key string) error
}

type Signer interface {
	PhotoURL(photoID string) string
	Verify(photoID, exp, sig string) bool
}

type Service struct {
	repo   Repository
	store  Store
	signer Signer
}

func NewService(repo Repository, store Store, signer Signer) *Service {
	return &Service{repo: repo, store: store, signer: signer}
}

func (s *Service) List(ctx context.Context, userID string) ([]profiles.Photo, error) {
	list, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]profiles.Photo, 0, len(list))
	for _, p := range list {
		out = append(out, profiles.Photo{ID: p.ID, URL: s.signer.PhotoURL(p.ID), Position: p.Position, Width: p.Width, Height: p.Height})
	}
	return out, nil
}

// Upload validates, re-encodes and stores a new photo at the end of the
// user's gallery.
func (s *Service) Upload(ctx context.Context, userID string, raw []byte) ([]profiles.Photo, error) {
	img, err := ProcessUpload(raw)
	if err != nil {
		return nil, err
	}
	photoID, err := newUUID()
	if err != nil {
		return nil, err
	}
	key := photoID + ".jpg"
	if err := s.store.Put(key, img.Data); err != nil {
		return nil, err
	}
	if err := s.repo.Add(ctx, userID, photoID, key, img.Width, img.Height, len(img.Data)); err != nil {
		s.removeFile(key)
		if errors.Is(err, ErrRepositoryFull) {
			return nil, ErrTooManyPhotos
		}
		return nil, err
	}
	return s.List(ctx, userID)
}

// Replace swaps the image of an existing photo, keeping its position. A new
// photo id is not issued, but the storage key changes so cached copies of
// the previous image cannot be served again.
func (s *Service) Replace(ctx context.Context, userID, photoID string, raw []byte) ([]profiles.Photo, error) {
	img, err := ProcessUpload(raw)
	if err != nil {
		return nil, err
	}
	suffix, err := newUUID()
	if err != nil {
		return nil, err
	}
	key := suffix + ".jpg"
	if err := s.store.Put(key, img.Data); err != nil {
		return nil, err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, key, img.Width, img.Height, len(img.Data))
	if err != nil {
		s.removeFile(key)
		if errors.Is(err, ErrRepositoryNotFound) {
			return nil, ErrPhotoNotFound
		}
		return nil, err
	}
	s.removeFile(oldKey)
	return s.List(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) ([]profiles.Photo, error) {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return nil, ErrPhotoNotFound
		}
		return nil, err
	}
	s.removeFile(key)
	return s.List(ctx, userID)
}

// Reorder sets a new order; the first photo becomes the primary one.
func (s *Service) Reorder(ctx context.Context, userID string, photoIDs []string) ([]profiles.Photo, error) {
	seen := make(map[string]struct{}, len(photoIDs))
	normalized := make([]string, 0, len(photoIDs))
	for _, id := range photoIDs {
		id = strings.ToLower(strings.TrimSpace(id))
		if !httpx.IsUUID(id) {
			return nil, ErrInvalidOrder
		}
		if _, dup := seen[id]; dup {
			return nil, ErrDuplicateIDs
		}
		seen[id] = struct{}{}
		normalized = append(normalized, id)
	}
	if err := s.repo.Reorder(ctx, userID, normalized); err != nil {
		if errors.Is(err, ErrRepositoryMismatch) {
			return nil, ErrInvalidOrder
		}
		return nil, err
	}
	return s.List(ctx, userID)
}

// Resolve returns the file path of a photo when the signed URL is valid.
func (s *Service) Resolve(ctx context.Context, photoID, exp, sig string) (string, error) {
	if !s.signer.Verify(photoID, exp, sig) {
		return "", ErrPhotoNotFound
	}
	key, err := s.repo.StorageKey(ctx, photoID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return "", ErrPhotoNotFound
		}
		return "", err
	}
	path, err := s.store.Path(key)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return "", ErrPhotoNotFound
		}
		return "", err
	}
	return path, nil
}

func (s *Service) removeFile(key string) {
	if err := s.store.Delete(key); err != nil {
		log.Printf(`{"event":"photo_file_delete_error","key":%q,"error":%q}`, key, err.Error())
	}
}

func newUUID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
