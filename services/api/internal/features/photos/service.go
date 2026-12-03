package photos

import (
	"context"
	"errors"
	"io"
	"log"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/storage"
)

var ErrDuplicateIDs = errors.New("duplicate photo ids")

// MeLoader returns the refreshed private profile after a mutation.
type MeLoader interface {
	Me(ctx context.Context, userID string) (profiles.Me, error)
}

type Service struct {
	repo   Repository
	store  storage.Store
	signer *storage.URLSigner
	me     MeLoader
}

func NewService(repo Repository, store storage.Store, signer *storage.URLSigner, me MeLoader) *Service {
	return &Service{repo: repo, store: store, signer: signer, me: me}
}

func (s *Service) photos(ctx context.Context, userID string) ([]profiles.Photo, error) {
	me, err := s.me.Me(ctx, userID)
	if err != nil {
		return nil, err
	}
	return me.Photos, nil
}

func (s *Service) storeImage(raw []byte) (newPhoto, error) {
	img, err := processImage(raw)
	if err != nil {
		return newPhoto{}, err
	}
	key, err := storage.NewKey()
	if err != nil {
		return newPhoto{}, err
	}
	if err := s.store.Put(key, img.Data); err != nil {
		return newPhoto{}, err
	}
	return newPhoto{StorageKey: key, SizeBytes: len(img.Data), Width: img.Width, Height: img.Height}, nil
}

func (s *Service) removeObject(key string) {
	if err := s.store.Delete(key); err != nil {
		log.Printf(`{"event":"storage_delete_failed","error":%q}`, err.Error())
	}
}

func (s *Service) Upload(ctx context.Context, userID string, raw []byte) ([]profiles.Photo, error) {
	p, err := s.storeImage(raw)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Add(ctx, userID, p); err != nil {
		s.removeObject(p.StorageKey)
		return nil, err
	}
	return s.photos(ctx, userID)
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, raw []byte) ([]profiles.Photo, error) {
	p, err := s.storeImage(raw)
	if err != nil {
		return nil, err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, p)
	if err != nil {
		s.removeObject(p.StorageKey)
		return nil, err
	}
	s.removeObject(oldKey)
	return s.photos(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) ([]profiles.Photo, error) {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		return nil, err
	}
	s.removeObject(key)
	return s.photos(ctx, userID)
}

func (s *Service) Reorder(ctx context.Context, userID string, photoIDs []string) ([]profiles.Photo, error) {
	seen := map[string]bool{}
	for _, id := range photoIDs {
		if seen[id] {
			return nil, ErrDuplicateIDs
		}
		seen[id] = true
	}
	if err := s.repo.Reorder(ctx, userID, photoIDs); err != nil {
		return nil, err
	}
	return s.photos(ctx, userID)
}

// OpenMedia returns the object if the signed URL is valid and the photo
// still exists (deleted photos stop being served immediately).
func (s *Service) OpenMedia(ctx context.Context, key, exp, sig string) (io.ReadSeekCloser, error) {
	if !storage.ValidKey(key) || !s.signer.Verify(key, exp, sig) {
		return nil, ErrNotFound
	}
	exists, err := s.repo.KeyExists(ctx, key)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}
	f, err := s.store.Open(key)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, ErrNotFound
	}
	return f, err
}
