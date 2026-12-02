package photos

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"strings"
	"time"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/storage"
)

var (
	ErrPhotoNotFound = apperr.NotFound("photo_not_found", "Photo introuvable.")
	ErrPhotoLimit    = apperr.Conflict("photo_limit", "Vous pouvez ajouter jusqu'à 6 photos.")
	ErrLastPhoto     = apperr.Conflict("last_photo", "Gardez au moins une photo : remplacez-la plutôt que de la supprimer.")
	ErrInvalidOrder  = apperr.BadRequest("invalid_order", "L'ordre fourni ne correspond pas à vos photos.")
)

// URLSigner signs and verifies media URLs.
type URLSigner interface {
	PhotoURL(photoID string) string
	Verify(photoID, exp, sig string) bool
}

type Service struct {
	repo   Repository
	store  storage.Store
	signer URLSigner
}

func NewService(repo Repository, store storage.Store, signer URLSigner) *Service {
	return &Service{repo: repo, store: store, signer: signer}
}

func (s *Service) List(ctx context.Context, userID string) ([]PhotoResponse, error) {
	stored, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]PhotoResponse, 0, len(stored))
	for _, p := range stored {
		out = append(out, s.view(p))
	}
	return out, nil
}

func (s *Service) Upload(ctx context.Context, userID string, raw []byte) (PhotoResponse, error) {
	img, err := ProcessImage(raw)
	if err != nil {
		return PhotoResponse{}, err
	}
	key, err := s.save(ctx, img)
	if err != nil {
		return PhotoResponse{}, err
	}
	photo, err := s.repo.Create(ctx, userID, key, len(img.Data), img.Width, img.Height)
	if err != nil {
		s.removeFile(ctx, key)
		if errors.Is(err, ErrRepoLimit) {
			return PhotoResponse{}, ErrPhotoLimit
		}
		return PhotoResponse{}, err
	}
	return s.view(photo), nil
}

// Replace swaps the picture in place. The photo gets a new id so previously issued signed
// URLs can never serve the new picture.
func (s *Service) Replace(ctx context.Context, userID, photoID string, raw []byte) (PhotoResponse, error) {
	img, err := ProcessImage(raw)
	if err != nil {
		return PhotoResponse{}, err
	}
	key, err := s.save(ctx, img)
	if err != nil {
		return PhotoResponse{}, err
	}
	oldKey, photo, err := s.repo.Replace(ctx, userID, photoID, key, len(img.Data), img.Width, img.Height)
	if err != nil {
		s.removeFile(ctx, key)
		if errors.Is(err, ErrRepoNotFound) {
			return PhotoResponse{}, ErrPhotoNotFound
		}
		return PhotoResponse{}, err
	}
	s.removeFile(ctx, oldKey)
	return s.view(photo), nil
}

func (s *Service) Delete(ctx context.Context, userID, photoID string) error {
	key, err := s.repo.Delete(ctx, userID, photoID)
	if err != nil {
		switch {
		case errors.Is(err, ErrRepoNotFound):
			return ErrPhotoNotFound
		case errors.Is(err, ErrRepoLastPhoto):
			return ErrLastPhoto
		}
		return err
	}
	s.removeFile(ctx, key)
	return nil
}

func (s *Service) Reorder(ctx context.Context, userID string, ids []string) ([]PhotoResponse, error) {
	seen := map[string]bool{}
	normalized := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.ToLower(strings.TrimSpace(id))
		if !httpx.IsUUID(id) || seen[id] {
			return nil, ErrInvalidOrder
		}
		seen[id] = true
		normalized = append(normalized, id)
	}
	if err := s.repo.Reorder(ctx, userID, normalized); err != nil {
		if errors.Is(err, ErrRepoMismatch) {
			return nil, ErrInvalidOrder
		}
		return nil, err
	}
	return s.List(ctx, userID)
}

// OpenSigned returns the stored file for a valid signed URL.
func (s *Service) OpenSigned(ctx context.Context, photoID, exp, sig string) (storage.Object, time.Time, error) {
	if !s.signer.Verify(photoID, exp, sig) {
		return nil, time.Time{}, apperr.Forbidden("invalid_signature", "Lien expiré ou invalide.")
	}
	key, err := s.repo.GetStorageKey(ctx, photoID)
	if err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return nil, time.Time{}, ErrPhotoNotFound
		}
		return nil, time.Time{}, err
	}
	obj, mod, err := s.store.Open(ctx, key)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil, time.Time{}, ErrPhotoNotFound
		}
		return nil, time.Time{}, err
	}
	return obj, mod, nil
}

func (s *Service) save(ctx context.Context, img ProcessedImage) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	key := hex.EncodeToString(buf) + ".jpg"
	if err := s.store.Put(ctx, key, img.Data); err != nil {
		return "", err
	}
	return key, nil
}

func (s *Service) removeFile(ctx context.Context, key string) {
	if err := s.store.Delete(ctx, key); err != nil {
		log.Printf(`{"event":"file_delete_error","key":%q,"error":%q}`, key, err.Error())
	}
}

func (s *Service) view(p StoredPhoto) PhotoResponse {
	return PhotoResponse{ID: p.ID, URL: s.signer.PhotoURL(p.ID), Position: p.Position, Width: p.Width, Height: p.Height}
}
