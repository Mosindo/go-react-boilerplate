package photos

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"log"

	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/storage"
)

type Service struct {
	repo   Repository
	store  storage.Storage
	signer *media.Signer
}

func NewService(repo Repository, store storage.Storage, signer *media.Signer) *Service {
	return &Service{repo: repo, store: store, signer: signer}
}

func (s *Service) toViews(items []Photo) []View {
	views := make([]View, 0, len(items))
	for _, p := range items {
		views = append(views, View{
			ID:       p.ID,
			URL:      s.signer.PhotoURL(p.ID),
			Position: p.Position,
			Width:    p.Width,
			Height:   p.Height,
		})
	}
	return views
}

func (s *Service) List(ctx context.Context, userID string) ([]View, error) {
	items, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.toViews(items), nil
}

// ViewsForUsers returns ordered photo views for many users in one query.
func (s *Service) ViewsForUsers(ctx context.Context, userIDs []string) (map[string][]View, error) {
	items, err := s.repo.ListByUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	grouped := make(map[string][]Photo, len(userIDs))
	for _, p := range items {
		grouped[p.UserID] = append(grouped[p.UserID], p)
	}
	out := make(map[string][]View, len(grouped))
	for userID, photos := range grouped {
		out[userID] = s.toViews(photos)
	}
	return out, nil
}

func (s *Service) storeProcessed(ctx context.Context, raw []byte) (string, ProcessedImage, error) {
	processed, err := ProcessImage(raw)
	if err != nil {
		return "", ProcessedImage{}, err
	}
	key, err := newStorageKey()
	if err != nil {
		return "", ProcessedImage{}, err
	}
	if err := s.store.Put(ctx, key, processed.Data); err != nil {
		return "", ProcessedImage{}, err
	}
	return key, processed, nil
}

func (s *Service) Upload(ctx context.Context, userID string, raw []byte) ([]View, error) {
	key, processed, err := s.storeProcessed(ctx, raw)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.Insert(ctx, userID, key, processed.Width, processed.Height, len(processed.Data)); err != nil {
		s.deleteKey(ctx, key)
		return nil, err
	}
	return s.List(ctx, userID)
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, raw []byte) ([]View, error) {
	key, processed, err := s.storeProcessed(ctx, raw)
	if err != nil {
		return nil, err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, key, processed.Width, processed.Height, len(processed.Data))
	if err != nil {
		s.deleteKey(ctx, key)
		return nil, err
	}
	s.deleteKey(ctx, oldKey)
	return s.List(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) ([]View, error) {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		return nil, err
	}
	s.deleteKey(ctx, key)
	return s.List(ctx, userID)
}

func (s *Service) Reorder(ctx context.Context, userID string, photoIDs []string) ([]View, error) {
	if err := s.repo.Reorder(ctx, userID, photoIDs); err != nil {
		return nil, err
	}
	return s.List(ctx, userID)
}

// Open returns the stored bytes of a photo after verifying its signed URL.
func (s *Service) Open(ctx context.Context, photoID, exp, sig string) (io.ReadSeekCloser, Photo, error) {
	if !s.signer.Verify(photoID, exp, sig) {
		return nil, Photo{}, ErrPhotoNotFound
	}
	photo, err := s.repo.Get(ctx, photoID)
	if err != nil {
		return nil, Photo{}, err
	}
	f, err := s.store.Open(ctx, photo.StorageKey)
	if err != nil {
		return nil, Photo{}, ErrPhotoNotFound
	}
	return f, photo, nil
}

// ListUserStorageKeys and DeleteStorageKeys implement auth.MediaCleaner.
func (s *Service) ListUserStorageKeys(ctx context.Context, userID string) ([]string, error) {
	return s.repo.StorageKeysByUser(ctx, userID)
}

func (s *Service) DeleteStorageKeys(ctx context.Context, keys []string) {
	for _, key := range keys {
		s.deleteKey(ctx, key)
	}
}

func (s *Service) deleteKey(ctx context.Context, key string) {
	if err := s.store.Delete(ctx, key); err != nil {
		log.Printf(`{"event":"photo_storage_delete_failed","key":%q,"error":%q}`, key, err.Error())
	}
}

func newStorageKey() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "photos/" + hex.EncodeToString(buf) + ".jpg", nil
}
