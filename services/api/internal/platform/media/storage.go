package media

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

var storageKeyPattern = regexp.MustCompile(`^[a-f0-9]{2}/[a-f0-9]{32}\.jpg$`)

var ErrInvalidKey = errors.New("invalid storage key")

// Storage persists processed photos on the local filesystem. Keys are random
// and server-generated, so user input never reaches a filesystem path.
type Storage struct {
	root string
}

func NewStorage(root string) (*Storage, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o750); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	return &Storage{root: abs}, nil
}

// Save writes data under a fresh random key and returns that key.
func (s *Storage) Save(data []byte) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	name := hex.EncodeToString(buf)
	key := name[:2] + "/" + name + OutputExtension
	path, err := s.Path(key)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return "", err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o640); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return key, nil
}

// Path resolves a storage key to an absolute path after strict validation.
func (s *Storage) Path(key string) (string, error) {
	if !storageKeyPattern.MatchString(key) {
		return "", ErrInvalidKey
	}
	return filepath.Join(s.root, filepath.FromSlash(key)), nil
}

// Delete removes stored files; missing files are ignored.
func (s *Storage) Delete(keys ...string) error {
	var firstErr error
	for _, key := range keys {
		path, err := s.Path(key)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
