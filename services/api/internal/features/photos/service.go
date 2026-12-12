package photos

import (
	"context"
	"errors"
	"io"
	"log"

	"example.com/api/internal/platform/storage"
)

type Service struct {
	repo   Repository
	store  storage.Store
	signer *Signer
}

func NewService(repo Repository, store storage.Store, signer *Signer) *Service {
	return &Service{repo: repo, store: store, signer: signer}
}

// ToPublic converts stored photos into API photos with signed URLs.
func (s *Service) ToPublic(list []StoredPhoto) []Photo {
	out := make([]Photo, 0, len(list))
	for _, p := range list {
		out = append(out, Photo{ID: p.ID, URL: s.signer.URL(p.ID), Position: p.Position, Width: p.Width, Height: p.Height})
	}
	return out
}

// PhotosByUsers returns the public photos of several users (one query).
func (s *Service) PhotosByUsers(ctx context.Context, userIDs []string) (map[string][]Photo, error) {
	stored, err := s.repo.ListByUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]Photo, len(stored))
	for userID, list := range stored {
		out[userID] = s.ToPublic(list)
	}
	return out, nil
}

func (s *Service) List(ctx context.Context, userID string) ([]Photo, error) {
	byUser, err := s.PhotosByUsers(ctx, []string{userID})
	if err != nil {
		return nil, err
	}
	if byUser[userID] == nil {
		return []Photo{}, nil
	}
	return byUser[userID], nil
}

func (s *Service) Upload(ctx context.Context, userID string, raw []byte) (Photo, error) {
	img, err := ProcessUpload(raw)
	if err != nil {
		return Photo{}, err
	}
	key, err := s.save(ctx, img)
	if err != nil {
		return Photo{}, err
	}
	stored, err := s.repo.Insert(ctx, userID, key, img.Width, img.Height, len(img.Data))
	if err != nil {
		s.deleteFile(ctx, key)
		return Photo{}, err
	}
	return s.ToPublic([]StoredPhoto{stored})[0], nil
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, raw []byte) (Photo, error) {
	img, err := ProcessUpload(raw)
	if err != nil {
		return Photo{}, err
	}
	key, err := s.save(ctx, img)
	if err != nil {
		return Photo{}, err
	}
	stored, oldKey, err := s.repo.Replace(ctx, userID, photoID, key, img.Width, img.Height, len(img.Data))
	if err != nil {
		s.deleteFile(ctx, key)
		return Photo{}, err
	}
	s.deleteFile(ctx, oldKey)
	return s.ToPublic([]StoredPhoto{stored})[0], nil
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) error {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		return err
	}
	s.deleteFile(ctx, key)
	return nil
}

func (s *Service) Reorder(ctx context.Context, userID string, photoIDs []string) ([]Photo, error) {
	seen := make(map[string]bool, len(photoIDs))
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

// Open returns the image of a photo after verifying its URL signature.
func (s *Service) Open(ctx context.Context, photoID, exp, sig string) (io.ReadSeekCloser, error) {
	if !s.signer.Verify(photoID, exp, sig) {
		return nil, ErrPhotoNotFound
	}
	key, err := s.repo.StorageKey(ctx, photoID)
	if err != nil {
		return nil, err
	}
	f, err := s.store.Open(ctx, key)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, ErrPhotoNotFound
	}
	return f, err
}

func (s *Service) save(ctx context.Context, img ProcessedImage) (string, error) {
	key, err := storage.NewKey()
	if err != nil {
		return "", err
	}
	if err := s.store.Put(ctx, key, img.Data); err != nil {
		return "", err
	}
	return key, nil
}

func (s *Service) deleteFile(ctx context.Context, key string) {
	if err := s.store.Delete(ctx, key); err != nil {
		log.Printf(`{"event":"photo_delete_error","error":%q}`, err.Error())
	}
}
