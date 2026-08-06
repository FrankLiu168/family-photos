package storage

import (
	"io"
	"os"
	"path/filepath"
)

type LocalStorage struct {
	baseDir string
}

func NewLocalStorage(baseDir string) *LocalStorage {
	os.MkdirAll(baseDir, 0755)
	return &LocalStorage{baseDir: baseDir}
}

func (s *LocalStorage) Save(albumID, fileName string, reader io.Reader) (string, error) {
	dir := filepath.Join(s.baseDir, albumID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	path := filepath.Join(dir, fileName)
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	if _, err := io.Copy(f, reader); err != nil {
		return "", err
	}
	return path, nil
}

func (s *LocalStorage) GetPath(albumID, fileName string) string {
	return filepath.Join(s.baseDir, albumID, fileName)
}

func (s *LocalStorage) Delete(path string) error {
	return os.Remove(path)
}

func (s *LocalStorage) DeleteDir(albumID string) error {
	return os.RemoveAll(filepath.Join(s.baseDir, albumID))
}