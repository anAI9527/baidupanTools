package session

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/zalando/go-keyring"
)

type LoginStatus struct {
	LoggedIn           bool   `json:"loggedIn"`
	Quota              int64  `json:"quota"`
	Used               int64  `json:"used"`
	PersistenceWarning string `json:"persistenceWarning"`
}

type Manager struct {
	mu      sync.RWMutex
	factory func(string) baidu.Client
	store   Store
	client  baidu.Client
}

func NewManager(factory func(string) baidu.Client, store Store) *Manager {
	return &Manager{factory: factory, store: store}
}

func (m *Manager) Activate(cookie string, remember bool) (LoginStatus, error) {
	cookie = strings.TrimSpace(cookie)
	if cookie == "" {
		return LoginStatus{}, errors.New("Cookie 不能为空")
	}

	client := m.factory(cookie)
	total, used, err := client.Quota()
	if err != nil {
		return LoginStatus{}, err
	}

	m.mu.Lock()
	m.client = client
	m.mu.Unlock()

	status := LoginStatus{LoggedIn: true, Quota: total, Used: used}
	if remember {
		if err := m.store.Save(cookie); err != nil {
			status.PersistenceWarning = fmt.Sprintf("Cookie 保存失败: %v", err)
		}
	} else if err := m.store.Delete(); err != nil {
		status.PersistenceWarning = fmt.Sprintf("旧 Cookie 清除失败: %v", err)
	}
	return status, nil
}

func (m *Manager) Restore() (LoginStatus, error) {
	cookie, err := m.store.Load()
	if errors.Is(err, keyring.ErrNotFound) {
		return LoginStatus{}, nil
	}
	if err != nil {
		return LoginStatus{}, err
	}

	client := m.factory(cookie)
	total, used, err := client.Quota()
	if err != nil {
		return LoginStatus{}, err
	}

	m.mu.Lock()
	m.client = client
	m.mu.Unlock()
	return LoginStatus{LoggedIn: true, Quota: total, Used: used}, nil
}

func (m *Manager) Logout() error {
	m.mu.Lock()
	m.client = nil
	m.mu.Unlock()
	return m.store.Delete()
}

func (m *Manager) Current() (baidu.Client, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.client == nil {
		return nil, errors.New("请先登录百度网盘")
	}
	return m.client, nil
}
