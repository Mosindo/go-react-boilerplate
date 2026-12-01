package photos

import (
	"context"
	"errors"
	"log"

	"example.com/api/internal/platform/media"
)

var (
	ErrNotFound      = errors.New("photo not found")
	ErrLimitReached  = errors.New("you can have at most 6 photos")
	ErrProfileNeeded = errors.New("create your profile before adding photos")
	ErrBadOrder      = errors.New("order must list every photo exactly once")
	ErrLastPhoto     = errors.New("at least one photo is required; replace it instead")
)

type Service struct {
	repo    Repository
	storage media.Storage
	signer  *media.Signer
}

func NewService(repo Repository, storage media.Storage, signer *media.Signer) *Service {
	return &Service{repo: repo, storage: storage, signer: signer}
}

func (s *Service) List(ctx context.Context, userID string) ([]PhotoResponse, error) {
	photos, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]PhotoResponse, 0, len(photos))
	for _, p := range photos {
		out = append(out, PhotoResponse{ID: p.ID, URL: s.signer.PhotoURL(p.ID), Width: p.Width, Height: p.Height, Position: p.Position})
	}
	return out, nil
}

// store sanitises and persists an upload, returning its new storage key.
func (s *Service) store(ctx context.Context, raw []byte) (string, media.ProcessedImage, error) {
	img, err := media.ProcessPhoto(raw)
	if err != nil {
		return "", media.ProcessedImage{}, err
	}
	key, err := media.NewPhotoKey()
	if err != nil {
		return "", media.ProcessedImage{}, err
	}
	if err := s.storage.Save(ctx, key, img.Data); err != nil {
		return "", media.ProcessedImage{}, err
	}
	return key, img, nil
}

func (s *Service) Add(ctx context.Context, userID string, raw []byte) ([]PhotoResponse, error) {
	key, img, err := s.store(ctx, raw)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.Insert(ctx, userID, key, img.Width, img.Height, len(img.Data)); err != nil {
		s.deleteQuietly(ctx, key)
		switch {
		case errors.Is(err, ErrRepoLimit):
			return nil, ErrLimitReached
		case errors.Is(err, ErrRepoNoProfile):
			return nil, ErrProfileNeeded
		}
		return nil, err
	}
	return s.List(ctx, userID)
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, raw []byte) ([]PhotoResponse, error) {
	key, img, err := s.store(ctx, raw)
	if err != nil {
		return nil, err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, key, img.Width, img.Height, len(img.Data))
	if err != nil {
		s.deleteQuietly(ctx, key)
		if errors.Is(err, ErrRepoNotFound) {
			return nil, ErrNotFound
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
		case errors.Is(err, ErrRepoNotFound):
			return nil, ErrNotFound
		case errors.Is(err, ErrRepoLastPhoto):
			return nil, ErrLastPhoto
		}
		return nil, err
	}
	s.deleteQuietly(ctx, key)
	return s.List(ctx, userID)
}

func (s *Service) Reorder(ctx context.Context, userID string, photoIDs []string) ([]PhotoResponse, error) {
	if err := s.repo.Reorder(ctx, userID, photoIDs); err != nil {
		if errors.Is(err, ErrRepoBadOrder) {
			return nil, ErrBadOrder
		}
		return nil, err
	}
	return s.List(ctx, userID)
}

// Open returns the stored file behind a verified signed URL.
func (s *Service) Open(ctx context.Context, photoID, exp, sig string) (media.Object, error) {
	if !s.signer.Verify(photoID, exp, sig) {
		return media.Object{}, ErrNotFound
	}
	key, err := s.repo.StorageKey(ctx, photoID)
	if err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return media.Object{}, ErrNotFound
		}
		return media.Object{}, err
	}
	obj, err := s.storage.Open(ctx, key)
	if errors.Is(err, media.ErrNotFound) {
		return media.Object{}, ErrNotFound
	}
	return obj, err
}

// CollectUserMedia implements auth.AccountDataPurger.
func (s *Service) CollectUserMedia(ctx context.Context, userID string) ([]string, error) {
	return s.repo.StorageKeysForUser(ctx, userID)
}

// PurgeMedia implements auth.AccountDataPurger.
func (s *Service) PurgeMedia(ctx context.Context, keys []string) {
	for _, k := range keys {
		s.deleteQuietly(ctx, k)
	}
}

func (s *Service) deleteQuietly(ctx context.Context, key string) {
	if err := s.storage.Delete(ctx, key); err != nil {
		log.Printf(`{"event":"media_delete_error","error":%q}`, err.Error())
	}
}
