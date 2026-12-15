package photos

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"log"

	"example.com/api/internal/platform/imaging"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/storage"
)

type Service struct {
	repo    Repository
	storage storage.Storage
	signer  *media.Signer
}

func NewService(repo Repository, store storage.Storage, signer *media.Signer) *Service {
	return &Service{repo: repo, storage: store, signer: signer}
}

func (s *Service) List(ctx context.Context, userID string) ([]Photo, error) {
	items, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.sign(items), nil
}

// store sanitizes the upload and writes it under a random key.
func (s *Service) store(ctx context.Context, r io.Reader) (NewPhoto, error) {
	img, err := imaging.Process(r)
	if err != nil {
		return NewPhoto{}, err
	}
	key, err := newKey()
	if err != nil {
		return NewPhoto{}, err
	}
	if err := s.storage.Put(ctx, key, img.Data); err != nil {
		return NewPhoto{}, err
	}
	return NewPhoto{StorageKey: key, Mime: img.Mime, Width: img.Width, Height: img.Height, SizeBytes: len(img.Data)}, nil
}

func (s *Service) Upload(ctx context.Context, userID string, r io.Reader) ([]Photo, error) {
	if err := s.repo.CanAdd(ctx, userID); err != nil {
		return nil, err
	}
	np, err := s.store(ctx, r)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.Add(ctx, userID, np); err != nil {
		s.deleteObject(ctx, np.StorageKey)
		return nil, err
	}
	return s.List(ctx, userID)
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, r io.Reader) ([]Photo, error) {
	np, err := s.store(ctx, r)
	if err != nil {
		return nil, err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, np)
	if err != nil {
		s.deleteObject(ctx, np.StorageKey)
		return nil, err
	}
	s.deleteObject(ctx, oldKey)
	return s.List(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) ([]Photo, error) {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		return nil, err
	}
	s.deleteObject(ctx, key)
	return s.List(ctx, userID)
}

func (s *Service) Reorder(ctx context.Context, userID string, photoIDs []string) ([]Photo, error) {
	seen := map[string]bool{}
	for _, id := range photoIDs {
		if seen[id] {
			return nil, ErrInvalidOrder
		}
		seen[id] = true
	}
	if err := s.repo.Reorder(ctx, userID, photoIDs); err != nil {
		return nil, err
	}
	return s.List(ctx, userID)
}

// Open returns the object behind a verified signed media URL.
func (s *Service) Open(ctx context.Context, key, exp, sig string) (io.ReadSeekCloser, bool, error) {
	if !storage.ValidKey(key) || !s.signer.Verify(key, exp, sig) {
		return nil, false, nil
	}
	f, err := s.storage.Open(ctx, key)
	if err != nil {
		return nil, true, err
	}
	return f, true, nil
}

func (s *Service) deleteObject(ctx context.Context, key string) {
	if err := s.storage.Delete(ctx, key); err != nil {
		log.Printf(`{"event":"photo_storage_delete_error","key":%q,"error":%q}`, key, err.Error())
	}
}

func (s *Service) sign(items []Photo) []Photo {
	out := make([]Photo, 0, len(items))
	for _, p := range items {
		p.URL = s.signer.URL(p.StorageKey)
		out = append(out, p)
	}
	return out
}

func newKey() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "photos/" + hex.EncodeToString(b) + ".jpg", nil
}
