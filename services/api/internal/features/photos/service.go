package photos

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"strings"

	"example.com/api/internal/platform/storage"
)

type Service struct {
	repo     Repository
	store    storage.Store
	signer   *storage.Signer
	maxBytes int64
}

func NewService(repo Repository, store storage.Store, signer *storage.Signer, maxBytes int64) *Service {
	return &Service{repo: repo, store: store, signer: signer, maxBytes: maxBytes}
}

func (s *Service) List(ctx context.Context, userID string) ([]PhotoResponse, error) {
	photos, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.toResponses(photos), nil
}

// Upload sanitises the image, stores it, then records it. The file is removed
// again if the database rejects it (e.g. photo limit reached concurrently).
func (s *Service) Upload(ctx context.Context, userID string, r io.Reader) ([]PhotoResponse, error) {
	key, processed, err := s.storeProcessed(ctx, userID, r)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.Insert(ctx, userID, NewPhoto{StorageKey: key, SizeBytes: len(processed.Data), Width: processed.Width, Height: processed.Height}); err != nil {
		s.deleteQuietly(ctx, key)
		return nil, err
	}
	return s.List(ctx, userID)
}

// Replace swaps the file behind an existing photo, keeping its position.
func (s *Service) Replace(ctx context.Context, userID, photoID string, r io.Reader) ([]PhotoResponse, error) {
	key, processed, err := s.storeProcessed(ctx, userID, r)
	if err != nil {
		return nil, err
	}
	oldKey, err := s.repo.Replace(ctx, userID, photoID, NewPhoto{StorageKey: key, SizeBytes: len(processed.Data), Width: processed.Width, Height: processed.Height})
	if err != nil {
		s.deleteQuietly(ctx, key)
		return nil, err
	}
	s.deleteQuietly(ctx, oldKey)
	return s.List(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) ([]PhotoResponse, error) {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		return nil, err
	}
	s.deleteQuietly(ctx, key)
	return s.List(ctx, userID)
}

func (s *Service) Reorder(ctx context.Context, userID string, ids []string) ([]PhotoResponse, error) {
	normalized := make([]string, len(ids))
	for i, id := range ids {
		normalized[i] = strings.ToLower(id)
	}
	if err := s.repo.Reorder(ctx, userID, normalized); err != nil {
		return nil, err
	}
	return s.List(ctx, userID)
}

// Open returns the file behind a signed media URL.
func (s *Service) Open(ctx context.Context, key, exp, sig string) (io.ReadSeekCloser, error) {
	if !storage.ValidKey(key) || !s.signer.Verify(key, exp, sig) {
		return nil, storage.ErrNotFound
	}
	return s.store.Open(ctx, key)
}

func (s *Service) storeProcessed(ctx context.Context, userID string, r io.Reader) (string, Processed, error) {
	processed, err := ProcessImage(r, s.maxBytes)
	if err != nil {
		return "", Processed{}, err
	}
	suffix, err := randomHex(16)
	if err != nil {
		return "", Processed{}, err
	}
	key := "photos/" + strings.ToLower(userID) + "/" + suffix + ".jpg"
	if err := s.store.Put(ctx, key, bytes.NewReader(processed.Data)); err != nil {
		return "", Processed{}, err
	}
	return key, processed, nil
}

func (s *Service) deleteQuietly(ctx context.Context, key string) {
	if err := s.store.Delete(ctx, key); err != nil && !errors.Is(err, storage.ErrNotFound) {
		log.Printf(`{"event":"photo_delete_failed","key":%q,"error":%q}`, key, err.Error())
	}
}

func (s *Service) toResponses(photos []StoredPhoto) []PhotoResponse {
	out := make([]PhotoResponse, 0, len(photos))
	for _, p := range photos {
		out = append(out, PhotoResponse{ID: p.ID, URL: s.signer.URL(p.StorageKey), Width: p.Width, Height: p.Height, Position: p.Position})
	}
	return out
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
