package photos

import (
	"context"
	"log"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/imageproc"
	"example.com/api/internal/platform/storage"
)

type Service struct {
	repo  Repository
	store storage.Store
}

func NewService(repo Repository, store storage.Store) *Service {
	return &Service{repo: repo, store: store}
}

// save validates, normalises and stores an upload, returning the new row data.
func (s *Service) save(raw []byte) (NewPhoto, error) {
	img, err := imageproc.Process(raw)
	if err != nil {
		return NewPhoto{}, err
	}
	key, err := storage.NewKey()
	if err != nil {
		return NewPhoto{}, err
	}
	if err := s.store.Put(key, img.Data); err != nil {
		return NewPhoto{}, err
	}
	return NewPhoto{StorageKey: key, Width: img.Width, Height: img.Height, SizeBytes: len(img.Data)}, nil
}

func (s *Service) discard(key string) {
	if err := s.store.Delete(key); err != nil {
		log.Printf(`{"event":"photo_file_delete_failed","key":%q,"error":%q}`, key, err.Error())
	}
}

func (s *Service) Add(ctx context.Context, userID string, raw []byte, urlFor func(string) string) (Photo, error) {
	existing, err := s.repo.List(ctx, userID)
	if err != nil {
		return Photo{}, err
	}
	if len(existing) >= profiles.MaxPhotos {
		return Photo{}, ErrLimitReached
	}
	np, err := s.save(raw)
	if err != nil {
		return Photo{}, err
	}
	stored, err := s.repo.Add(ctx, userID, np, profiles.MaxPhotos)
	if err != nil {
		s.discard(np.StorageKey)
		return Photo{}, err
	}
	return stored.ToPhoto(urlFor), nil
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, raw []byte, urlFor func(string) string) (Photo, error) {
	np, err := s.save(raw)
	if err != nil {
		return Photo{}, err
	}
	stored, oldKey, err := s.repo.Replace(ctx, userID, photoID, np)
	if err != nil {
		s.discard(np.StorageKey)
		return Photo{}, err
	}
	s.discard(oldKey)
	return stored.ToPhoto(urlFor), nil
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) error {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		return err
	}
	s.discard(key)
	return nil
}

func (s *Service) Reorder(ctx context.Context, userID string, photoIDs []string, urlFor func(string) string) ([]Photo, error) {
	seen := map[string]bool{}
	for _, id := range photoIDs {
		if !httpx.IsUUID(id) || seen[id] {
			return nil, httpx.NewValidationError("photoIds", "invalid")
		}
		seen[id] = true
	}
	if len(photoIDs) == 0 || len(photoIDs) > profiles.MaxPhotos {
		return nil, httpx.NewValidationError("photoIds", "invalid")
	}
	if err := s.repo.Reorder(ctx, userID, photoIDs); err != nil {
		return nil, err
	}
	list, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]Photo, 0, len(list))
	for _, p := range list {
		out = append(out, p.ToPhoto(urlFor))
	}
	return out, nil
}
