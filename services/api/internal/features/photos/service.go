package photos

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"time"

	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/storage"
)

type Service struct {
	repo    Repository
	storage storage.Storage
	signer  *media.Signer
	now     func() time.Time
}

func NewService(repo Repository, store storage.Storage, signer *media.Signer) *Service {
	return &Service{repo: repo, storage: store, signer: signer, now: time.Now}
}

func (s *Service) List(ctx context.Context, userID string) ([]Photo, error) {
	items, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.toPhotos(items), nil
}

func (s *Service) Upload(ctx context.Context, userID string, raw []byte) (Photo, error) {
	key, img, err := s.store(ctx, userID, raw)
	if err != nil {
		return Photo{}, err
	}
	created, err := s.repo.Create(ctx, storedPhoto{
		UserID:     userID,
		StorageKey: key,
		MimeType:   "image/jpeg",
		SizeBytes:  len(img.Data),
		Width:      img.Width,
		Height:     img.Height,
	})
	if err != nil {
		s.deleteObject(ctx, key)
		return Photo{}, err
	}
	return s.toPhoto(created), nil
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, raw []byte) (Photo, error) {
	key, img, err := s.store(ctx, userID, raw)
	if err != nil {
		return Photo{}, err
	}
	oldKey, updated, err := s.repo.Replace(ctx, userID, photoID, storedPhoto{
		StorageKey: key,
		MimeType:   "image/jpeg",
		SizeBytes:  len(img.Data),
		Width:      img.Width,
		Height:     img.Height,
	})
	if err != nil {
		s.deleteObject(ctx, key)
		return Photo{}, err
	}
	s.deleteObject(ctx, oldKey)
	return s.toPhoto(updated), nil
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) ([]Photo, error) {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		return nil, err
	}
	s.deleteObject(ctx, key)
	return s.List(ctx, userID)
}

func (s *Service) Reorder(ctx context.Context, userID string, ids []string) ([]Photo, error) {
	if err := s.repo.Reorder(ctx, userID, ids); err != nil {
		return nil, err
	}
	return s.List(ctx, userID)
}

// Open returns the binary content of a photo after verifying its signed URL.
func (s *Service) Open(ctx context.Context, photoID, exp, sig string) (storage.Object, error) {
	if !s.signer.Verify(photoID, exp, sig, s.now()) {
		return storage.Object{}, ErrPhotoNotFound
	}
	p, err := s.repo.Get(ctx, photoID)
	if err != nil {
		return storage.Object{}, err
	}
	return s.storage.Open(ctx, p.StorageKey)
}

// StorageKeysForUser and DeleteObjects let account deletion purge files.
func (s *Service) StorageKeysForUser(ctx context.Context, userID string) ([]string, error) {
	return s.repo.StorageKeysForUser(ctx, userID)
}

func (s *Service) DeleteObjects(ctx context.Context, keys []string) {
	for _, key := range keys {
		s.deleteObject(ctx, key)
	}
}

func (s *Service) store(ctx context.Context, userID string, raw []byte) (string, processedImage, error) {
	img, err := processImage(raw)
	if err != nil {
		return "", processedImage{}, err
	}
	suffix := make([]byte, 16)
	if _, err := rand.Read(suffix); err != nil {
		return "", processedImage{}, err
	}
	key := "photos/" + userID + "/" + hex.EncodeToString(suffix) + ".jpg"
	if err := s.storage.Put(ctx, key, img.Data); err != nil {
		return "", processedImage{}, err
	}
	return key, img, nil
}

func (s *Service) deleteObject(ctx context.Context, key string) {
	if key == "" {
		return
	}
	if err := s.storage.Delete(ctx, key); err != nil {
		log.Printf(`{"event":"photo_delete_failed","error":%q}`, err.Error())
	}
}

func (s *Service) toPhotos(items []storedPhoto) []Photo {
	out := make([]Photo, 0, len(items))
	for _, p := range items {
		out = append(out, s.toPhoto(p))
	}
	return out
}

func (s *Service) toPhoto(p storedPhoto) Photo {
	return Photo{
		ID:        p.ID,
		URL:       s.signer.PhotoURL(p.ID, s.now()),
		Position:  p.Position,
		Width:     p.Width,
		Height:    p.Height,
		CreatedAt: p.CreatedAt,
	}
}
