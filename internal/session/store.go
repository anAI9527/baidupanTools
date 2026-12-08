package session

import (
	"errors"

	"github.com/zalando/go-keyring"
)

const (
	serviceName = "BaiduPanTools"
	accountName = "baidu-cookie"
)

type Store interface {
	Load() (string, error)
	Save(cookie string) error
	Delete() error
}

type keyringStore struct{}

func NewKeyringStore() Store {
	return keyringStore{}
}

func (keyringStore) Load() (string, error) {
	return keyring.Get(serviceName, accountName)
}

func (keyringStore) Save(cookie string) error {
	return keyring.Set(serviceName, accountName, cookie)
}

func (keyringStore) Delete() error {
	err := keyring.Delete(serviceName, accountName)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

type MemoryStore struct {
	Value string
}

func (s *MemoryStore) Load() (string, error) {
	if s.Value == "" {
		return "", keyring.ErrNotFound
	}
	return s.Value, nil
}

func (s *MemoryStore) Save(cookie string) error {
	s.Value = cookie
	return nil
}

func (s *MemoryStore) Delete() error {
	s.Value = ""
	return nil
}
