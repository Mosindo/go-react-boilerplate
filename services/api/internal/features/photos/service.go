package photos

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/imaging"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/storage"
)

var (
	ErrPhotoNotFound   = apperr.NotFound("photo_not_found", "photo not found")
	ErrPhotoLimit      = apperr.Conflict("photo_limit", "you can upload up to 6 photos")
	ErrOrderMismatch   = apperr.Invalid("invalid_order", "the order must list each of your photos exactly once")
	ErrUnsupportedType = apperr.Invalid("unsupported_image", "only JPEG, PNG or WebP images are accepted")
	ErrImageTooSmall   = apperr.Invalid("image_too_small", "image must be at least 200x200 pixels")
	ErrImageTooLarge   = apperr.New(apperr.KindTooLarge, "image_too_large", "image is too large")
	ErrImageCorrupt    = apperr.Invalid("image_corrupt", "image could not be read")
)

type Service struct {
	repo   Repository
	store  storage.Store
	signer *media.Signer
}

func NewService(repo Repository, store storage.Store, signer *media.Signer) *Service {
	return &Service{repo: repo, store: store, signer: signer}
}

func (s *Service) toPhotos(rows []profiles.PhotoRow) []profiles.Photo {
	out := make([]profiles.Photo, 0, len(rows))
	for _, r := range rows {
		out = append(out, profiles.PhotoFromRow(s.signer, r))
	}
	return out
}

func (s *Service) List(ctx context.Context, userID string) ([]profiles.Photo, error) {
	rows, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.toPhotos(rows), nil
}

func mapImagingError(err error) error {
	switch {
	case errors.Is(err, imaging.ErrUnsupportedType):
		return ErrUnsupportedType
	case errors.Is(err, imaging.ErrTooSmall):
		return ErrImageTooSmall
	case errors.Is(err, imaging.ErrTooLarge):
		return ErrImageTooLarge
	case errors.Is(err, imaging.ErrCorrupt):
		return ErrImageCorrupt
	default:
		return err
	}
}

// storeImage validates, normalises and writes both renditions. It returns the
// new storage key and a cleanup function to undo the write.
func (s *Service) storeImage(data []byte) (string, imaging.Result, func(), error) {
	res, err := imaging.Process(data)
	if err != nil {
		return "", imaging.Result{}, nil, mapImagingError(err)
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", imaging.Result{}, nil, err
	}
	key := hex.EncodeToString(buf)
	cleanup := func() { s.removeFiles(key) }
	if err := s.store.Put(key+".jpg", res.Full); err != nil {
		return "", imaging.Result{}, nil, err
	}
	if err := s.store.Put(key+"_thumb.jpg", res.Thumb); err != nil {
		cleanup()
		return "", imaging.Result{}, nil, err
	}
	return key, res, cleanup, nil
}

func (s *Service) removeFiles(key string) {
	for _, name := range []string{key + ".jpg", key + "_thumb.jpg"} {
		if err := s.store.Delete(name); err != nil {
			log.Printf(`{"event":"photo_file_delete_failed","key":%q,"error":%q}`, name, err.Error())
		}
	}
}

func (s *Service) Upload(ctx context.Context, userID string, data []byte) (profiles.Photo, error) {
	key, res, cleanup, err := s.storeImage(data)
	if err != nil {
		return profiles.Photo{}, err
	}
	row, err := s.repo.Insert(ctx, userID, key, res.Width, res.Height, len(res.Full))
	if err != nil {
		cleanup()
		if errors.Is(err, errRepoLimit) {
			return profiles.Photo{}, ErrPhotoLimit
		}
		return profiles.Photo{}, err
	}
	return profiles.PhotoFromRow(s.signer, row), nil
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, data []byte) (profiles.Photo, error) {
	key, res, cleanup, err := s.storeImage(data)
	if err != nil {
		return profiles.Photo{}, err
	}
	oldKey, row, err := s.repo.Replace(ctx, userID, photoID, key, res.Width, res.Height, len(res.Full))
	if err != nil {
		cleanup()
		if errors.Is(err, errRepoNotFound) {
			return profiles.Photo{}, ErrPhotoNotFound
		}
		return profiles.Photo{}, err
	}
	s.removeFiles(oldKey)
	return profiles.PhotoFromRow(s.signer, row), nil
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) error {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return ErrPhotoNotFound
		}
		return err
	}
	s.removeFiles(key)
	return nil
}

func (s *Service) Reorder(ctx context.Context, userID string, ids []string) ([]profiles.Photo, error) {
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			return nil, ErrOrderMismatch
		}
		seen[id] = true
	}
	if err := s.repo.Reorder(ctx, userID, ids); err != nil {
		if errors.Is(err, errRepoMismatch) {
			return nil, ErrOrderMismatch
		}
		return nil, err
	}
	return s.List(ctx, userID)
}

// PrepareAccountDeletion collects the user's files before the account row is
// deleted and returns a function removing them afterwards.
func (s *Service) PrepareAccountDeletion(ctx context.Context, userID string) (func(), error) {
	keys, err := s.repo.StorageKeys(ctx, userID)
	if err != nil {
		return nil, err
	}
	return func() {
		for _, k := range keys {
			s.removeFiles(k)
		}
	}, nil
}

// Open serves a stored file after verifying its signed URL.
func (s *Service) VerifyMedia(file, exp, sig string) bool {
	return storage.ValidKey(file) && s.signer.Verify(file, exp, sig)
}

func (s *Service) Store() storage.Store { return s.store }
