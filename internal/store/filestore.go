package store

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type FileStore struct {
	dir string
}

func NewFileStore(dir string) (*FileStore, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir file store: %w", err)
	}
	return &FileStore{dir: dir}, nil
}

func (fs *FileStore) Save(fileID string, r io.Reader) (int64, error) {
	f, err := os.Create(fs.path(fileID))
	if err != nil {
		return 0, fmt.Errorf("create file: %w", err)
	}

	n, copyErr := io.Copy(f, r)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(fs.path(fileID))
		return 0, fmt.Errorf("copy file: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(fs.path(fileID))
		return 0, fmt.Errorf("close file: %w", closeErr)
	}

	return n, nil
}

func (fs *FileStore) Open(fileID string) (io.ReadCloser, error) {
	return os.Open(fs.path(fileID))
}

func (fs *FileStore) Delete(fileID string) error {
	err := os.Remove(fs.path(fileID))
	if err != nil && os.IsNotExist(err) {
		return nil
	}
	return err
}

func (fs *FileStore) path(fileID string) string {
	return filepath.Join(fs.dir, fileID)
}
