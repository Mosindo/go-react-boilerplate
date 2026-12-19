package photos

import (
	"context"
	"errors"
	"io"
	"log"
	"strings"

	"example.com/api/internal/platform/imaging"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/storage"
)

var (
	ErrPhotoNotFound = errors.New("photo not found")
	ErrTooManyPhotos = errors.New("a profile can hold at most 6 photos")
	ErrLastPhoto     = errors.New("a profile needs at least one photo; replace it instead")
	ErrInvalidOrder  = errors.New("photo order must list every photo exactly once")
)

type Service struct {
	repo    Repository
	storage storage.Storage
	signer  *media.Signer
}

func NewService(repo Repository, s storage.Storage, signer *media.Signer) *Service {
	return &Service{repo: repo, storage: s, signer: signer}
}

func (s *Service) List(ctx context.Context, userID string) ([]PhotoResponse, error) {
	photos, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]PhotoResponse, 0, len(photos))
	for _, p := range photos {
		out = append(out, PhotoResponse{ID: p.ID, URL: s.signer.URL(p.ID), Position: p.Position, Width: p.Width, Height: p.Height})
	}
	return out, nil
}

// store validates and re-encodes the upload, then writes it to storage.
func (s *Service) store(ctx context.Context, userID string, raw []byte) (Photo, error) {
	img, err := imaging.Process(raw)
	if err != nil {
		return Photo{}, err
	}
	key, err := storage.NewKey("photos", ".jpg")
	if err != nil {
		return Photo{}, err
	}
	if err := s.storage.Put(ctx, key, img.Data); err != nil {
		return Photo{}, err
	}
	return Photo{UserID: userID, StorageKey: key, MimeType: img.MimeType, SizeBytes: len(img.Data), Width: img.Width, Height: img.Height}, nil
}

func (s *Service) Upload(ctx context.Context, userID string, raw []byte) ([]PhotoResponse, error) {
	p, err := s.store(ctx, userID, raw)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.Insert(ctx, p); err != nil {
		s.discard(ctx, p.StorageKey)
		return nil, err
	}
	return s.List(ctx, userID)
}

func (s *Service) Replace(ctx context.Context, userID, photoID string, raw []byte) ([]PhotoResponse, error) {
	p, err := s.store(ctx, userID, raw)
	if err != nil {
		return nil, err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, p)
	if err != nil {
		s.discard(ctx, p.StorageKey)
		if errors.Is(err, errRepoNotFound) {
			return nil, ErrPhotoNotFound
		}
		return nil, err
	}
	s.discard(ctx, oldKey)
	return s.List(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) ([]PhotoResponse, error) {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return nil, ErrPhotoNotFound
		}
		return nil, err
	}
	s.discard(ctx, key)
	return s.List(ctx, userID)
}

func (s *Service) Reorder(ctx context.Context, userID string, ids []string) ([]PhotoResponse, error) {
	normalized := make([]string, 0, len(ids))
	for _, id := range ids {
		normalized = append(normalized, strings.ToLower(strings.TrimSpace(id)))
	}
	if err := s.repo.Reorder(ctx, userID, normalized); err != nil {
		return nil, err
	}
	return s.List(ctx, userID)
}

// OpenMedia returns the file behind a signed media URL.
func (s *Service) OpenMedia(ctx context.Context, photoID, exp, sig string) (Photo, io.ReadSeekCloser, error) {
	if !s.signer.Verify(photoID, exp, sig) {
		return Photo{}, nil, ErrPhotoNotFound
	}
	p, err := s.repo.GetForMedia(ctx, photoID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return Photo{}, nil, ErrPhotoNotFound
		}
		return Photo{}, nil, err
	}
	f, err := s.storage.Open(ctx, p.StorageKey)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return Photo{}, nil, ErrPhotoNotFound
		}
		return Photo{}, nil, err
	}
	return p, f, nil
}

func (s *Service) discard(ctx context.Context, key string) {
	if err := s.storage.Delete(ctx, key); err != nil {
		log.Printf(`{"event":"photo_discard_error","key":%q,"error":%q}`, key, err.Error())
	}
}
