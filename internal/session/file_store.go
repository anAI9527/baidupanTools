package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type FileStore struct {
	path string
}

type sessionFile struct {
	Cookie string `json:"cookie"`
}

func NewFileStore(path string) Store {
	return &FileStore{path: path}
}

func (s *FileStore) Load() (string, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}

	var stored sessionFile
	if err := json.Unmarshal(data, &stored); err != nil {
		return "", fmt.Errorf("解析登录配置失败: %w", err)
	}
	if stored.Cookie == "" {
		return "", ErrNotFound
	}
	return stored.Cookie, nil
}

func (s *FileStore) Save(cookie string) error {
	if cookie == "" {
		return fmt.Errorf("Cookie 不能为空")
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}

	data, err := json.Marshal(sessionFile{Cookie: cookie})
	if err != nil {
		return err
	}

	temp, err := os.CreateTemp(dir, ".session-*")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)

	if err := temp.Chmod(0o600); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tempPath, s.path); err != nil {
		if removeErr := os.Remove(s.path); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			return err
		}
		return os.Rename(tempPath, s.path)
	}
	return nil
}

func (s *FileStore) Delete() error {
	err := os.Remove(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
