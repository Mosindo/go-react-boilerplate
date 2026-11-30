// Package storage persists binary objects. The LocalDisk implementation is
// used by default; another backend (S3, GCS...) only has to satisfy Store.
package storage

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

var ErrInvalidKey = errors.New("invalid storage key")

// Keys are generated server side; this pattern forbids path traversal.
var keyPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,80}\.jpg$`)

type Store interface {
	Put(key string, data []byte) error
	Open(key string) (io.ReadSeekCloser, os.FileInfo, error)
	Delete(key string) error
}

type LocalDisk struct {
	dir string
}

func NewLocalDisk(dir string) (*LocalDisk, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o750); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	return &LocalDisk{dir: abs}, nil
}

func ValidKey(key string) bool {
	return keyPattern.MatchString(key)
}

func (d *LocalDisk) path(key string) (string, error) {
	if !ValidKey(key) {
		return "", ErrInvalidKey
	}
	return filepath.Join(d.dir, key), nil
}

// Put writes atomically (temp file + rename) so readers never see partial files.
func (d *LocalDisk) Put(key string, data []byte) error {
	p, err := d.path(key)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(d.dir, ".upload-*")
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
	if err := os.Chmod(tmpName, 0o640); err != nil {
		os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, p)
}

func (d *LocalDisk) Open(key string) (io.ReadSeekCloser, os.FileInfo, error) {
	p, err := d.path(key)
	if err != nil {
		return nil, nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	return f, info, nil
}

func (d *LocalDisk) Delete(key string) error {
	p, err := d.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
