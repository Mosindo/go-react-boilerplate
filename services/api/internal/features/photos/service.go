package photos

import (
	"context"
	"errors"
	"io"
	"log"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/storage"
)

type Signer interface {
	URL(key string) string
	Verify(key, exp, sig string) bool
}

type Service struct {
	repo    Repository
	storage storage.Storage
	signer  Signer
}

func NewService(repo Repository, store storage.Storage, signer Signer) *Service {
	return &Service{repo: repo, storage: store, signer: signer}
}

func (s *Service) List(ctx context.Context, userID string) ([]profiles.PhotoResponse, error) {
	photos, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]profiles.PhotoResponse, 0, len(photos))
	for _, p := range photos {
		out = append(out, profiles.PhotoResponse{ID: p.ID, URL: s.signer.URL(p.StorageKey), Width: p.Width, Height: p.Height, Position: p.Position})
	}
	return out, nil
}

// store processes and writes an image, returning its key and metadata.
func (s *Service) store(ctx context.Context, raw []byte) (string, Processed, error) {
	processed, err := Process(raw)
	if err != nil {
		return "", Processed{}, err
	}
	key, err := storage.NewKey()
	if err != nil {
		return "", Processed{}, err
	}
	if err := s.storage.Put(ctx, key, processed.Data); err != nil {
		return "", Processed{}, err
	}
	return key, processed, nil
}

func (s *Service) Upload(ctx context.Context, userID string, raw []byte) ([]profiles.PhotoResponse, error) {
	key, processed, err := s.store(ctx, raw)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.Add(ctx, userID, key, processed.Width, processed.Height, len(processed.Data)); err != nil {
		s.remove(ctx, key)
		return nil, err
	}
	return s.List(ctx, userID)
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, raw []byte) ([]profiles.PhotoResponse, error) {
	key, processed, err := s.store(ctx, raw)
	if err != nil {
		return nil, err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, key, processed.Width, processed.Height, len(processed.Data))
	if err != nil {
		s.remove(ctx, key)
		return nil, err
	}
	s.remove(ctx, oldKey)
	return s.List(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) ([]profiles.PhotoResponse, error) {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		return nil, err
	}
	s.remove(ctx, key)
	return s.List(ctx, userID)
}

func (s *Service) Reorder(ctx context.Context, userID string, ids []string) ([]profiles.PhotoResponse, error) {
	if err := s.repo.Reorder(ctx, userID, ids); err != nil {
		return nil, err
	}
	return s.List(ctx, userID)
}

// Open returns the media object if the signed URL is valid.
func (s *Service) Open(ctx context.Context, key, exp, sig string) (io.ReadSeekCloser, error) {
	if !storage.ValidKey(key) || !s.signer.Verify(key, exp, sig) {
		return nil, storage.ErrNotFound
	}
	return s.storage.Open(ctx, key)
}

func (s *Service) remove(ctx context.Context, key string) {
	if err := s.storage.Delete(ctx, key); err != nil && !errors.Is(err, storage.ErrNotFound) {
		log.Printf(`{"event":"media_delete_error","key":%q,"error":%q}`, key, err.Error())
	}
}
