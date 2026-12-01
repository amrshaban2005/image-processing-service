package storage

import (
	"context"
	"os"
	"path/filepath"
)

type LocalStorage struct {
	basePath string
}

func NewLocalStorage(basePath string) *LocalStorage {
	return &LocalStorage{basePath: basePath}
}

func (s *LocalStorage) Save(
	ctx context.Context,
	path string,
	data []byte,
) error {
	fullPath := filepath.Join(s.basePath, path)

	if err := os.MkdirAll(
		filepath.Dir(fullPath),
		0755,
	); err != nil {
		return err
	}

	return os.WriteFile(fullPath, data, 0600)
}

func (s *LocalStorage) Read(
	ctx context.Context,
	path string,
) ([]byte, error) {
	return os.ReadFile(filepath.Join(s.basePath, path))
}

func (s *LocalStorage) Delete(
	ctx context.Context,
	path string,
) error {
	return os.Remove(filepath.Join(s.basePath, path))
}