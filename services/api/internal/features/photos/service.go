package photos

import (
	"context"
	"log"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/media"
)

type Service struct {
	repo    Repository
	storage *media.Storage
	signer  *media.Signer
}

func NewService(repo Repository, storage *media.Storage, signer *media.Signer) *Service {
	return &Service{repo: repo, storage: storage, signer: signer}
}

func (s *Service) List(ctx context.Context, userID string) ([]profiles.Photo, error) {
	stored, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]profiles.Photo, 0, len(stored))
	for _, p := range stored {
		out = append(out, profiles.Photo{ID: p.ID, URL: s.signer.PhotoURL(p.ID), Position: p.Position, Width: p.Width, Height: p.Height})
	}
	return out, nil
}

// Upload sanitises the image, stores it and appends it to the gallery.
func (s *Service) Upload(ctx context.Context, userID string, raw []byte) ([]profiles.Photo, error) {
	processed, err := media.ProcessUpload(raw)
	if err != nil {
		return nil, err
	}
	key, err := s.storage.Save(processed.Data)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.Insert(ctx, userID, processed, key); err != nil {
		s.removeFiles(key)
		return nil, err
	}
	return s.List(ctx, userID)
}

// Replace swaps the image of an existing photo, keeping its position.
func (s *Service) Replace(ctx context.Context, userID, photoID string, raw []byte) ([]profiles.Photo, error) {
	processed, err := media.ProcessUpload(raw)
	if err != nil {
		return nil, err
	}
	key, err := s.storage.Save(processed.Data)
	if err != nil {
		return nil, err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, processed, key)
	if err != nil {
		s.removeFiles(key)
		return nil, err
	}
	s.removeFiles(oldKey)
	return s.List(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) ([]profiles.Photo, error) {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		return nil, err
	}
	s.removeFiles(key)
	return s.List(ctx, userID)
}

// Reorder sets the gallery order; the first photo becomes the main photo.
func (s *Service) Reorder(ctx context.Context, userID string, photoIDs []string) ([]profiles.Photo, error) {
	if err := s.repo.Reorder(ctx, userID, photoIDs); err != nil {
		return nil, err
	}
	return s.List(ctx, userID)
}

// Resolve verifies a signed URL and returns the file path to serve.
func (s *Service) Resolve(ctx context.Context, photoID, exp, sig string) (string, error) {
	if !s.signer.Verify(photoID, exp, sig) {
		return "", ErrPhotoNotFound
	}
	key, err := s.repo.StorageKey(ctx, photoID)
	if err != nil {
		return "", err
	}
	return s.storage.Path(key)
}

// PrepareAccountDeletion collects the user's files so they can be removed
// once the account row (and photo metadata) is deleted.
func (s *Service) PrepareAccountDeletion(ctx context.Context, userID string) (func(), error) {
	keys, err := s.repo.StorageKeysByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return func() { s.removeFiles(keys...) }, nil
}

func (s *Service) removeFiles(keys ...string) {
	if err := s.storage.Delete(keys...); err != nil {
		log.Printf(`{"event":"photo_file_cleanup_error","error":%q}`, err.Error())
	}
}
