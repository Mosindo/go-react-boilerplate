// Package storage abstracts binary object storage (user photos). The local
// disk implementation is used by default; another backend (S3, GCS...) only
// needs to implement Store.
package storage

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

var (
	ErrNotFound   = errors.New("object not found")
	ErrInvalidKey = errors.New("invalid object key")
)

// Keys are generated server-side; this pattern rejects path traversal or any
// attacker-controlled name.
var keyPattern = regexp.MustCompile(`^[a-z0-9]+(/[a-z0-9-]+)*\.jpg$`)

func ValidKey(key string) bool {
	return len(key) <= 200 && keyPattern.MatchString(key)
}

type Store interface {
	Put(ctx context.Context, key string, r io.Reader) error
	Open(ctx context.Context, key string) (*os.File, error)
	Delete(ctx context.Context, key string) error
}

type LocalStore struct {
	root string
}

func NewLocalStore(root string) (*LocalStore, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o750); err != nil {
		return nil, fmt.Errorf("create storage dir: %w", err)
	}
	return &LocalStore{root: abs}, nil
}

func (s *LocalStore) path(key string) (string, error) {
	if !ValidKey(key) {
		return "", ErrInvalidKey
	}
	return filepath.Join(s.root, filepath.FromSlash(key)), nil
}

// Put writes atomically (temp file + rename) so readers never see partial files.
func (s *LocalStore) Put(_ context.Context, key string, r io.Reader) error {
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
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := io.Copy(tmp, r); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o640); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}

func (s *LocalStore) Open(_ context.Context, key string) (*os.File, error) {
	target, err := s.path(key)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(target)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	return f, err
}

func (s *LocalStore) Delete(_ context.Context, key string) error {
	target, err := s.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Signer produces short-lived HMAC-signed media URLs so images can be loaded
// by <Image> components (which cannot send Authorization headers) without
// making photos publicly enumerable.
type Signer struct {
	secret []byte
	window time.Duration
	now    func() time.Time
}

func NewSigner(appSecret []byte) *Signer {
	// Derive a dedicated key so media signatures can never be confused with JWTs.
	mac := hmac.New(sha256.New, appSecret)
	mac.Write([]byte("lueur-media-signing-v1"))
	return &Signer{secret: mac.Sum(nil), window: 12 * time.Hour, now: time.Now}
}

// URL returns a relative URL valid for 12 to 24 hours. Expiry is aligned on a
// 12h grid so the URL stays stable (and cacheable by clients) inside a window.
func (s *Signer) URL(key string) string {
	windowSeconds := int64(s.window.Seconds())
	exp := (s.now().Unix()/windowSeconds + 2) * windowSeconds
	return "/media/" + key + "?exp=" + strconv.FormatInt(exp, 10) + "&sig=" + s.sign(key, exp)
}

func (s *Signer) Verify(key, rawExp, sig string) bool {
	exp, err := strconv.ParseInt(rawExp, 10, 64)
	if err != nil || s.now().Unix() > exp {
		return false
	}
	expected := s.sign(key, exp)
	return hmac.Equal([]byte(expected), []byte(sig))
}

func (s *Signer) sign(key string, exp int64) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(key))
	mac.Write([]byte{0})
	mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}
