package photos

import (
	"context"
	"errors"
	"log"
	"strings"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/storage"
)

var (
	ErrPhotoNotFound = httpx.NotFound("photo_not_found", "photo not found")
	ErrPhotoLimit    = httpx.Conflict("photo_limit", "you can upload up to 6 photos")
	ErrInvalidOrder  = httpx.BadRequest("invalid_order", "the order must list each of your photos exactly once")
	ErrMediaNotFound = httpx.NotFound("media_not_found", "media not found")
)

type Service struct {
	repo     Repository
	storage  storage.Storage
	signer   *media.Signer
	profiles *profiles.Service
}

func NewService(repo Repository, store storage.Storage, signer *media.Signer, profileService *profiles.Service) *Service {
	return &Service{repo: repo, storage: store, signer: signer, profiles: profileService}
}

func (s *Service) List(ctx context.Context, userID string) ([]profiles.PhotoResponse, error) {
	photos, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.profiles.PhotoResponses(photos), nil
}

func (s *Service) Upload(ctx context.Context, userID string, data []byte) ([]profiles.PhotoResponse, error) {
	img, err := ProcessImage(data)
	if err != nil {
		return nil, err
	}
	key, err := s.store(ctx, img)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Insert(ctx, userID, key, img.Width, img.Height, len(img.Data)); err != nil {
		s.deleteFile(ctx, key)
		if errors.Is(err, errRepoLimit) {
			return nil, ErrPhotoLimit
		}
		return nil, err
	}
	return s.List(ctx, userID)
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, data []byte) ([]profiles.PhotoResponse, error) {
	img, err := ProcessImage(data)
	if err != nil {
		return nil, err
	}
	key, err := s.store(ctx, img)
	if err != nil {
		return nil, err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, key, img.Width, img.Height, len(img.Data))
	if err != nil {
		s.deleteFile(ctx, key)
		if errors.Is(err, errRepoNotFound) {
			return nil, ErrPhotoNotFound
		}
		return nil, err
	}
	s.deleteFile(ctx, oldKey)
	return s.List(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) ([]profiles.PhotoResponse, error) {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return nil, ErrPhotoNotFound
		}
		return nil, err
	}
	s.deleteFile(ctx, key)
	return s.List(ctx, userID)
}

func (s *Service) Reorder(ctx context.Context, userID string, photoIDs []string) ([]profiles.PhotoResponse, error) {
	seen := make(map[string]bool, len(photoIDs))
	normalized := make([]string, 0, len(photoIDs))
	for _, id := range photoIDs {
		id = strings.ToLower(strings.TrimSpace(id))
		if !httpx.IsUUID(id) || seen[id] {
			return nil, ErrInvalidOrder
		}
		seen[id] = true
		normalized = append(normalized, id)
	}
	if err := s.repo.Reorder(ctx, userID, normalized); err != nil {
		if errors.Is(err, errRepoBadOrder) {
			return nil, ErrInvalidOrder
		}
		return nil, err
	}
	return s.List(ctx, userID)
}

// OpenMedia serves a photo for a valid signed URL whose photo still exists.
func (s *Service) OpenMedia(ctx context.Context, key, exp, sig string) (storage.Object, error) {
	if !storage.ValidKey(key) || !s.signer.Verify(key, exp, sig) {
		return storage.Object{}, ErrMediaNotFound
	}
	exists, err := s.repo.KeyExists(ctx, key)
	if err != nil {
		return storage.Object{}, err
	}
	if !exists {
		return storage.Object{}, ErrMediaNotFound
	}
	obj, err := s.storage.Open(ctx, key)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return storage.Object{}, ErrMediaNotFound
		}
		return storage.Object{}, err
	}
	return obj, nil
}

func (s *Service) store(ctx context.Context, img ProcessedImage) (string, error) {
	key, err := storage.NewKey()
	if err != nil {
		return "", err
	}
	if err := s.storage.Put(ctx, key, img.Data); err != nil {
		return "", err
	}
	return key, nil
}

func (s *Service) deleteFile(ctx context.Context, key string) {
	if err := s.storage.Delete(ctx, key); err != nil {
		log.Printf(`{"event":"photo_file_delete_failed","key":%q,"error":%q}`, key, err.Error())
	}
}
