// Package storage keeps uploaded media on private local disk and issues
// short-lived signed URLs so that files are never publicly enumerable.
package storage

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

var (
	ErrInvalidKey = errors.New("invalid storage key")
	ErrNotFound   = errors.New("stored object not found")
)

// Keys are generated server-side; anything else is rejected to rule out path
// traversal.
var keyPattern = regexp.MustCompile(`^[a-f0-9-]{36}\.jpg$`)

type LocalStore struct {
	dir string
}

func NewLocalStore(dir string) (*LocalStore, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve upload dir: %w", err)
	}
	if err := os.MkdirAll(abs, 0o700); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	return &LocalStore{dir: abs}, nil
}

func (s *LocalStore) path(key string) (string, error) {
	if !keyPattern.MatchString(key) {
		return "", ErrInvalidKey
	}
	return filepath.Join(s.dir, key), nil
}

// Put writes data atomically (temp file + rename) with owner-only permissions.
func (s *LocalStore) Put(key string, data []byte) error {
	target, err := s.path(key)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmpName, target); err != nil {
		cleanup()
		return err
	}
	return nil
}

// Path returns the absolute file path for an existing key.
func (s *LocalStore) Path(key string) (string, error) {
	p, err := s.path(key)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(p); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrNotFound
		}
		return "", err
	}
	return p, nil
}

// Delete removes a key; deleting a missing key is not an error.
func (s *LocalStore) Delete(key string) error {
	p, err := s.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// URLSigner produces expiring HMAC signatures for media URLs. Expiry is
// bucketed to the hour so a given photo keeps the same URL for a while, which
// lets clients cache images efficiently.
type URLSigner struct {
	key []byte
	now func() time.Time
}

func NewURLSigner(secret []byte) *URLSigner {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("lueur-media-url-v1"))
	return &URLSigner{key: mac.Sum(nil), now: time.Now}
}

const signedURLBucket = time.Hour

func (s *URLSigner) sign(id string, exp int64) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(id))
	mac.Write([]byte{0})
	mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// PhotoURL returns a relative URL valid for at least one hour.
func (s *URLSigner) PhotoURL(photoID string) string {
	exp := s.now().Truncate(signedURLBucket).Add(2 * signedURLBucket).Unix()
	return fmt.Sprintf("/media/photos/%s?exp=%d&sig=%s", photoID, exp, s.sign(photoID, exp))
}

// Verify checks the signature and expiry of a media URL.
func (s *URLSigner) Verify(photoID, rawExp, sig string) bool {
	exp, err := strconv.ParseInt(rawExp, 10, 64)
	if err != nil || s.now().Unix() > exp {
		return false
	}
	return hmac.Equal([]byte(s.sign(photoID, exp)), []byte(sig))
}
