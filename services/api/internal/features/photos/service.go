package photos

import (
	"context"
	"errors"
	"log"
	"os"

	"example.com/api/internal/features/profiles"
	platformerrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/imaging"
	"example.com/api/internal/platform/storage"
)

var (
	ErrPhotoLimit       = platformerrors.Conflict("photo_limit", "you can upload up to 6 photos")
	ErrPhotoNotFound    = platformerrors.NotFound("photo_not_found", "photo not found")
	ErrInvalidOrder     = platformerrors.Invalid("invalid_photo_order", "the order must list each of your photos exactly once")
	ErrUnsupportedImage = platformerrors.Invalid("unsupported_image", "only JPEG, PNG and WebP images are accepted")
	ErrImageTooLarge    = platformerrors.Invalid("image_too_large", "image is too large (max 10 MB, 24 megapixels)")
	ErrImageTooSmall    = platformerrors.Invalid("image_too_small", "image is too small (min 200x200 px)")
	ErrImageCorrupted   = platformerrors.Invalid("image_corrupted", "image could not be read")
	ErrMediaNotFound    = platformerrors.NotFound("media_not_found", "media not found")
)

type Service struct {
	repo    Repository
	storage storage.Storage
	signer  *storage.Signer
}

func NewService(repo Repository, store storage.Storage, signer *storage.Signer) *Service {
	return &Service{repo: repo, storage: store, signer: signer}
}

func (s *Service) List(ctx context.Context, userID string) ([]profiles.Photo, error) {
	stored, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]profiles.Photo, 0, len(stored))
	for _, p := range stored {
		out = append(out, profiles.Photo{ID: p.ID, URL: s.signer.URL(p.StorageKey), Width: p.Width, Height: p.Height, Position: p.Position})
	}
	return out, nil
}

func (s *Service) process(ctx context.Context, userID string, raw []byte) (string, imaging.Result, error) {
	result, err := imaging.Process(raw)
	if err != nil {
		switch {
		case errors.Is(err, imaging.ErrUnsupportedType):
			return "", imaging.Result{}, ErrUnsupportedImage
		case errors.Is(err, imaging.ErrTooLarge):
			return "", imaging.Result{}, ErrImageTooLarge
		case errors.Is(err, imaging.ErrTooSmall):
			return "", imaging.Result{}, ErrImageTooSmall
		case errors.Is(err, imaging.ErrCorrupted):
			return "", imaging.Result{}, ErrImageCorrupted
		}
		return "", imaging.Result{}, err
	}
	key, err := storage.NewPhotoKey(userID)
	if err != nil {
		return "", imaging.Result{}, err
	}
	if err := s.storage.Put(ctx, key, result.Data); err != nil {
		return "", imaging.Result{}, err
	}
	return key, result, nil
}

func (s *Service) Add(ctx context.Context, userID string, raw []byte) error {
	key, res, err := s.process(ctx, userID, raw)
	if err != nil {
		return err
	}
	if err := s.repo.Add(ctx, userID, key, res.Width, res.Height, len(res.Data)); err != nil {
		s.removeFile(key)
		if errors.Is(err, errRepoLimit) {
			return ErrPhotoLimit
		}
		return err
	}
	return nil
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, raw []byte) error {
	key, res, err := s.process(ctx, userID, raw)
	if err != nil {
		return err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, key, res.Width, res.Height, len(res.Data))
	if err != nil {
		s.removeFile(key)
		if errors.Is(err, errRepoNotFound) {
			return ErrPhotoNotFound
		}
		return err
	}
	s.removeFile(oldKey)
	return nil
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) error {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrPhotoNotFound
		}
		return err
	}
	s.removeFile(key)
	return nil
}

func (s *Service) Reorder(ctx context.Context, userID string, photoIDs []string) error {
	seen := make(map[string]struct{}, len(photoIDs))
	for _, id := range photoIDs {
		if _, dup := seen[id]; dup {
			return ErrInvalidOrder
		}
		seen[id] = struct{}{}
	}
	if err := s.repo.Reorder(ctx, userID, photoIDs); err != nil {
		if errors.Is(err, errRepoMismatch) {
			return ErrInvalidOrder
		}
		return err
	}
	return nil
}

// OpenMedia verifies the signed URL before giving access to the file.
func (s *Service) OpenMedia(key, expires, signature string) (*os.File, error) {
	if !s.signer.Verify(key, expires, signature) {
		return nil, ErrMediaNotFound
	}
	f, err := s.storage.Open(key)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrMediaNotFound
		}
		return nil, err
	}
	return f, nil
}

func (s *Service) removeFile(key string) {
	if err := s.storage.Delete(key); err != nil {
		log.Printf(`{"event":"media_cleanup_failed","error":%q}`, err.Error())
	}
}
