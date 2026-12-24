package photos

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/storage"
)

const MaxPhotos = 6

var (
	ErrPhotoNotFound   = apperr.NotFound("photo_not_found", "photo not found")
	ErrPhotoLimit      = apperr.Conflict("photo_limit_reached", "you can upload up to 6 photos")
	ErrProfileRequired = apperr.Conflict("profile_required", "create your profile first")
	ErrBadOrdering     = apperr.Validation("invalid_photo_order", "photoIds must list every photo exactly once")
	ErrBusy            = apperr.New(http.StatusServiceUnavailable, "busy", "server is busy processing images, please retry")
)

type Service struct {
	repo    Repository
	storage storage.Storage
	signer  *media.Signer
	// slots bounds concurrent image decoding to cap memory usage.
	slots chan struct{}
}

func NewService(repo Repository, s storage.Storage, signer *media.Signer) *Service {
	return &Service{repo: repo, storage: s, signer: signer, slots: make(chan struct{}, 4)}
}

func (s *Service) List(ctx context.Context, userID string) ([]Photo, error) {
	stored, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]Photo, 0, len(stored))
	for _, p := range stored {
		out = append(out, Photo{ID: p.ID, URL: s.signer.PhotoURL(p.ID), Position: p.Position, Width: p.Width, Height: p.Height})
	}
	return out, nil
}

func (s *Service) Upload(ctx context.Context, userID string, data []byte) ([]Photo, error) {
	stored, err := s.processAndStore(ctx, userID, data)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Insert(ctx, userID, stored, MaxPhotos); err != nil {
		s.deleteFile(ctx, stored.StorageKey)
		return nil, mapRepoErr(err)
	}
	return s.List(ctx, userID)
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, data []byte) ([]Photo, error) {
	stored, err := s.processAndStore(ctx, userID, data)
	if err != nil {
		return nil, err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, stored)
	if err != nil {
		s.deleteFile(ctx, stored.StorageKey)
		return nil, mapRepoErr(err)
	}
	s.deleteFile(ctx, oldKey)
	return s.List(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) ([]Photo, error) {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		return nil, mapRepoErr(err)
	}
	s.deleteFile(ctx, key)
	return s.List(ctx, userID)
}

func (s *Service) Reorder(ctx context.Context, userID string, ids []string) ([]Photo, error) {
	normalized := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.ToLower(strings.TrimSpace(id))
		if slices.Contains(normalized, id) {
			return nil, ErrBadOrdering
		}
		normalized = append(normalized, id)
	}
	if err := s.repo.Reorder(ctx, userID, normalized); err != nil {
		return nil, mapRepoErr(err)
	}
	return s.List(ctx, userID)
}

// Open returns the stored object of a photo whose URL signature has
// already been verified by the handler.
func (s *Service) Open(ctx context.Context, photoID string) (storage.Object, error) {
	key, err := s.repo.StorageKey(ctx, photoID)
	if err != nil {
		return nil, mapRepoErr(err)
	}
	obj, err := s.storage.Open(ctx, key)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, ErrPhotoNotFound
	}
	return obj, err
}

func (s *Service) VerifyURL(photoID, exp, sig string) bool {
	_, ok := s.signer.Verify(photoID, exp, sig)
	return ok
}

func (s *Service) processAndStore(ctx context.Context, userID string, data []byte) (newPhoto, error) {
	select {
	case s.slots <- struct{}{}:
	case <-ctx.Done():
		return newPhoto{}, ErrBusy
	}
	img, err := func() (ProcessedImage, error) {
		// Deferred so that a panicking decoder cannot leak the slot.
		defer func() { <-s.slots }()
		return ProcessImage(data)
	}()
	if err != nil {
		return newPhoto{}, err
	}

	key, err := newStorageKey(userID)
	if err != nil {
		return newPhoto{}, err
	}
	if err := s.storage.Put(ctx, key, bytes.NewReader(img.Data)); err != nil {
		return newPhoto{}, err
	}
	return newPhoto{StorageKey: key, SizeBytes: len(img.Data), Width: img.Width, Height: img.Height}, nil
}

func (s *Service) deleteFile(ctx context.Context, key string) {
	if err := s.storage.Delete(ctx, key); err != nil {
		log.Printf(`{"event":"photo_file_delete_failed","key":%q,"error":%q}`, key, err.Error())
	}
}

func newStorageKey(userID string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "photos/" + strings.ToLower(userID) + "/" + hex.EncodeToString(b) + ".jpg", nil
}

func mapRepoErr(err error) error {
	switch {
	case errors.Is(err, errRepoNotFound):
		return ErrPhotoNotFound
	case errors.Is(err, errRepoLimit):
		return ErrPhotoLimit
	case errors.Is(err, errRepoNoProfile):
		return ErrProfileRequired
	case errors.Is(err, errRepoBadOrdering):
		return ErrBadOrdering
	default:
		return err
	}
}
