// Package storage stores user media on the local filesystem and issues
// short-lived signed URLs to read it. The Storage interface keeps the door open
// for an object store (S3, GCS...) without touching features.
package storage

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

var ErrInvalidKey = errors.New("invalid storage key")

// Keys look like "photos/<uuid>/<32 hex>.jpg"; nothing else is ever accepted,
// which rules out path traversal by construction.
var keyPattern = regexp.MustCompile(`^photos/[0-9a-f-]{36}/[0-9a-f]{32}\.jpg$`)

type Storage interface {
	Put(ctx context.Context, key string, data []byte) error
	Open(key string) (*os.File, error)
	Delete(key string) error
}

func ValidKey(key string) bool {
	return keyPattern.MatchString(key)
}

// NewPhotoKey returns a fresh random key for a user's photo.
func NewPhotoKey(userID string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	key := fmt.Sprintf("photos/%s/%s.jpg", userID, hex.EncodeToString(buf))
	if !ValidKey(key) {
		return "", ErrInvalidKey
	}
	return key, nil
}

type LocalStorage struct {
	root string
}

func NewLocalStorage(root string) (*LocalStorage, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o750); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	return &LocalStorage{root: abs}, nil
}

func (s *LocalStorage) path(key string) (string, error) {
	if !ValidKey(key) {
		return "", ErrInvalidKey
	}
	return filepath.Join(s.root, filepath.FromSlash(key)), nil
}

func (s *LocalStorage) Put(_ context.Context, key string, data []byte) error {
	target, err := s.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), ".upload-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, target); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}

func (s *LocalStorage) Open(key string) (*os.File, error) {
	target, err := s.path(key)
	if err != nil {
		return nil, err
	}
	return os.Open(target)
}

func (s *LocalStorage) Delete(key string) error {
	target, err := s.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Signer issues and verifies media URLs. Expiry is aligned on fixed windows so
// the same photo keeps the same URL for a while, which lets clients cache it.
type Signer struct {
	key    []byte
	window time.Duration
	now    func() time.Time
}

func NewSigner(secret []byte, window time.Duration) *Signer {
	derived := sha256.Sum256(append([]byte("braise-media-v1:"), secret...))
	return &Signer{key: derived[:], window: window, now: time.Now}
}

func (s *Signer) mac(key string, expires int64) string {
	h := hmac.New(sha256.New, s.key)
	_, _ = io.WriteString(h, key+"|"+strconv.FormatInt(expires, 10))
	return hex.EncodeToString(h.Sum(nil))
}

// URL returns a relative URL ("/media/...") valid for at least one window.
func (s *Signer) URL(key string) string {
	windowSeconds := int64(s.window.Seconds())
	now := s.now().Unix()
	expires := (now/windowSeconds + 2) * windowSeconds
	return "/media/" + key + "?exp=" + strconv.FormatInt(expires, 10) + "&sig=" + s.mac(key, expires)
}

func (s *Signer) Verify(key, rawExpires, signature string) bool {
	if !ValidKey(key) {
		return false
	}
	expires, err := strconv.ParseInt(rawExpires, 10, 64)
	if err != nil || s.now().Unix() > expires {
		return false
	}
	expected := s.mac(key, expires)
	return hmac.Equal([]byte(expected), []byte(signature))
}

// ParseURL is a test helper that splits a signed URL into its parts.
func ParseURL(raw string) (key, expires, signature string, err error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", "", "", err
	}
	if len(parsed.Path) <= len("/media/") {
		return "", "", "", ErrInvalidKey
	}
	return parsed.Path[len("/media/"):], parsed.Query().Get("exp"), parsed.Query().Get("sig"), nil
}
