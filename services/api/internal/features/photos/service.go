package photos

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/storage"
)

var (
	ErrPhotoNotFound = httpx.NewError(http.StatusNotFound, "photo_not_found", "photo not found")
	ErrPhotoLimit    = httpx.NewError(http.StatusConflict, "photo_limit", "you can upload up to 6 photos")
	ErrLastPhoto     = httpx.NewError(http.StatusConflict, "last_photo", "your profile needs at least one photo; replace it instead")
	ErrInvalidOrder  = httpx.NewError(http.StatusBadRequest, "invalid_order", "the order must list each of your photos exactly once")
	ErrMediaNotFound = httpx.NewError(http.StatusNotFound, "not_found", "media not found")
	ErrMissingUpload = httpx.NewError(http.StatusBadRequest, "missing_file", "attach an image in the 'photo' field")
)

type Service struct {
	repo   Repository
	store  storage.Store
	signer *storage.Signer
}

func NewService(repo Repository, store storage.Store, signer *storage.Signer) *Service {
	return &Service{repo: repo, store: store, signer: signer}
}

func (s *Service) List(ctx context.Context, userID string) ([]PhotoResponse, error) {
	stored, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]PhotoResponse, 0, len(stored))
	for _, p := range stored {
		out = append(out, s.toResponse(p))
	}
	return out, nil
}

func (s *Service) Upload(ctx context.Context, userID string, r io.Reader) ([]PhotoResponse, error) {
	key, img, err := s.processAndStore(ctx, r)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.Insert(ctx, userID, key, len(img.Data), img.Width, img.Height); err != nil {
		s.deleteQuietly(ctx, key)
		if errors.Is(err, ErrRepositoryFull) {
			return nil, ErrPhotoLimit
		}
		return nil, err
	}
	return s.List(ctx, userID)
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, r io.Reader) ([]PhotoResponse, error) {
	key, img, err := s.processAndStore(ctx, r)
	if err != nil {
		return nil, err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, key, len(img.Data), img.Width, img.Height)
	if err != nil {
		s.deleteQuietly(ctx, key)
		if errors.Is(err, ErrRepositoryNotFound) {
			return nil, ErrPhotoNotFound
		}
		return nil, err
	}
	s.deleteQuietly(ctx, oldKey)
	return s.List(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) ([]PhotoResponse, error) {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		switch {
		case errors.Is(err, ErrRepositoryNotFound):
			return nil, ErrPhotoNotFound
		case errors.Is(err, ErrRepositoryLast):
			return nil, ErrLastPhoto
		}
		return nil, err
	}
	s.deleteQuietly(ctx, key)
	return s.List(ctx, userID)
}

func (s *Service) Reorder(ctx context.Context, userID string, ids []string) ([]PhotoResponse, error) {
	normalized := make([]string, len(ids))
	for i, id := range ids {
		normalized[i] = strings.ToLower(strings.TrimSpace(id))
	}
	if err := s.repo.Reorder(ctx, userID, normalized); err != nil {
		if errors.Is(err, ErrRepositoryMismatch) {
			return nil, ErrInvalidOrder
		}
		return nil, err
	}
	return s.List(ctx, userID)
}

// OpenMedia verifies the signed URL and opens the stored object.
func (s *Service) OpenMedia(ctx context.Context, key, exp, sig string) (io.ReadCloser, error) {
	if !s.signer.Verify(key, exp, sig) {
		return nil, ErrMediaNotFound
	}
	rc, err := s.store.Open(ctx, key)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil, ErrMediaNotFound
		}
		return nil, err
	}
	return rc, nil
}

// UserStorageKeys and DeleteObjects implement auth.MediaCleaner.
func (s *Service) UserStorageKeys(ctx context.Context, userID string) ([]string, error) {
	return s.repo.StorageKeys(ctx, userID)
}

func (s *Service) DeleteObjects(ctx context.Context, keys []string) {
	for _, key := range keys {
		s.deleteQuietly(ctx, key)
	}
}

func (s *Service) processAndStore(ctx context.Context, r io.Reader) (string, ProcessedImage, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxUploadBytes+1))
	if err != nil {
		return "", ProcessedImage{}, ErrInvalidImage
	}
	img, err := ProcessImage(raw)
	if err != nil {
		return "", ProcessedImage{}, err
	}
	key, err := storage.NewKey()
	if err != nil {
		return "", ProcessedImage{}, err
	}
	if err := s.store.Put(ctx, key, bytes.NewReader(img.Data)); err != nil {
		return "", ProcessedImage{}, err
	}
	return key, img, nil
}

func (s *Service) deleteQuietly(ctx context.Context, key string) {
	if err := s.store.Delete(ctx, key); err != nil {
		log.Printf(`{"event":"media_delete_failed","error":%q}`, err.Error())
	}
}

func (s *Service) toResponse(p StoredPhoto) PhotoResponse {
	return PhotoResponse{ID: p.ID, URL: s.signer.URL(p.StorageKey), Width: p.Width, Height: p.Height, Position: p.Position}
}
