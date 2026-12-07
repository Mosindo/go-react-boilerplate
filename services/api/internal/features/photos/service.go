package photos

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log"

	"example.com/api/internal/platform/storage"
)

type Service struct {
	repo  Repository
	store storage.Storage
}

func NewService(repo Repository, store storage.Storage) *Service {
	return &Service{repo: repo, store: store}
}

func (s *Service) List(ctx context.Context, userID string) ([]Photo, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) Upload(ctx context.Context, userID string, raw []byte) ([]Photo, error) {
	img, err := Process(raw)
	if err != nil {
		return nil, err
	}
	key, err := s.persist(ctx, userID, img)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.Insert(ctx, newPhoto(userID, key, img)); err != nil {
		s.discard(ctx, key)
		return nil, err
	}
	return s.repo.List(ctx, userID)
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, raw []byte) ([]Photo, error) {
	img, err := Process(raw)
	if err != nil {
		return nil, err
	}
	key, err := s.persist(ctx, userID, img)
	if err != nil {
		return nil, err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, newPhoto(userID, key, img))
	if errors.Is(err, ErrProfileRequired) {
		err = ErrPhotoNotFound
	}
	if err != nil {
		s.discard(ctx, key)
		return nil, err
	}
	s.discard(ctx, oldKey)
	return s.repo.List(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) ([]Photo, error) {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if errors.Is(err, ErrProfileRequired) {
		return nil, ErrPhotoNotFound
	}
	if err != nil {
		return nil, err
	}
	s.discard(ctx, key)
	return s.repo.List(ctx, userID)
}

func (s *Service) Reorder(ctx context.Context, userID string, photoIDs []string) ([]Photo, error) {
	seen := make(map[string]struct{}, len(photoIDs))
	for _, id := range photoIDs {
		if _, dup := seen[id]; dup {
			return nil, ErrInvalidOrder
		}
		seen[id] = struct{}{}
	}
	if len(photoIDs) == 0 {
		return nil, ErrInvalidOrder
	}
	if err := s.repo.Reorder(ctx, userID, photoIDs); err != nil {
		return nil, err
	}
	return s.repo.List(ctx, userID)
}

// Open returns the bytes of a photo. Authorization is enforced upstream by
// the URL signature, which is only issued to members allowed to see it.
func (s *Service) Open(ctx context.Context, photoID string) (io.ReadCloser, Photo, error) {
	p, err := s.repo.GetServable(ctx, photoID)
	if err != nil {
		return nil, Photo{}, err
	}
	rc, err := s.store.Open(ctx, p.StorageKey)
	if err != nil {
		return nil, Photo{}, err
	}
	return rc, p, nil
}

func (s *Service) persist(ctx context.Context, userID string, img ProcessedImage) (string, error) {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	key := "photos/" + userID + "/" + hex.EncodeToString(random) + ".jpg"
	if err := s.store.Put(ctx, key, img.Data); err != nil {
		return "", err
	}
	return key, nil
}

func (s *Service) discard(ctx context.Context, key string) {
	if key == "" {
		return
	}
	if err := s.store.Delete(ctx, key); err != nil {
		log.Printf(`{"event":"photo_delete_failed","error":%q}`, err.Error())
	}
}

func newPhoto(userID, key string, img ProcessedImage) Photo {
	return Photo{
		UserID:     userID,
		StorageKey: key,
		MimeType:   "image/jpeg",
		SizeBytes:  len(img.Data),
		Width:      img.Width,
		Height:     img.Height,
	}
}
