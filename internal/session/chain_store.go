package session

import (
	"errors"
	"fmt"
)

type chainStore struct {
	loadStores []Store
	saveStores []Store
}

func NewChainStore(loadStores, saveStores []Store) Store {
	return &chainStore{loadStores: loadStores, saveStores: saveStores}
}

func (s *chainStore) Load() (string, error) {
	var lastErr error
	for _, store := range s.loadStores {
		cookie, err := store.Load()
		if err == nil {
			return cookie, nil
		}
		if !errors.Is(err, ErrNotFound) {
			lastErr = err
		}
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", ErrNotFound
}

func (s *chainStore) Save(cookie string) error {
	var lastErr error
	for _, store := range s.saveStores {
		if err := store.Save(cookie); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}
	if lastErr == nil {
		lastErr = errors.New("没有可用的登录状态存储")
	}
	return fmt.Errorf("保存登录状态失败: %w", lastErr)
}

func (s *chainStore) Delete() error {
	var lastErr error
	for _, store := range s.saveStores {
		if err := store.Delete(); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

func NewDefaultStore() Store {
	loadStores := []Store{NewKeyringStore()}
	saveStores := []Store{NewKeyringStore()}

	if path, err := AppConfigPath(); err == nil {
		fileStore := NewFileStore(path)
		loadStores = append(loadStores, fileStore)
		saveStores = append(saveStores, fileStore)
	}
	if path, err := BaiduPCSConfigPath(); err == nil {
		loadStores = append(loadStores, NewBaiduPCSConfigStore(path))
	}
	return NewChainStore(loadStores, saveStores)
}
