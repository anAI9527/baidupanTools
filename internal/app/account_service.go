package app

import (
	"fmt"
	"strings"

	"github.com/anAI9527/baidupanTools/internal/session"
)

type AccountStatus struct {
	LoggedIn           bool   `json:"loggedIn"`
	Quota              int64  `json:"quota"`
	Used               int64  `json:"used"`
	PersistenceWarning string `json:"persistenceWarning"`
}

type AccountService struct {
	sessions *session.Manager
	accounts *session.BaiduPCSConfigStore
}

func NewAccountService(manager *session.Manager) *AccountService {
	path, _ := session.BaiduPCSConfigPath()
	return NewAccountServiceWithConfig(manager, session.NewBaiduPCSConfigStore(path))
}

func NewAccountServiceWithConfig(manager *session.Manager, accounts *session.BaiduPCSConfigStore) *AccountService {
	return &AccountService{sessions: manager, accounts: accounts}
}

func (s *AccountService) Login(cookie string) (AccountStatus, error) {
	status, err := s.sessions.Activate(cookie)
	if err != nil {
		return AccountStatus(status), err
	}

	client, err := s.sessions.Current()
	if err != nil {
		return AccountStatus(status), err
	}
	profile, err := client.Profile()
	if err != nil {
		status.PersistenceWarning = appendWarning(status.PersistenceWarning, fmt.Sprintf("读取账号信息失败: %v", err))
		return AccountStatus(status), nil
	}
	if profile.Cookies == "" {
		profile.Cookies = strings.TrimSpace(cookie)
	}
	if err := s.accounts.Upsert(session.AccountCredential{
		UID:     uint64(profile.UID),
		BDUSS:   profile.BDUSS,
		STOKEN:  profile.STOKEN,
		Cookies: profile.Cookies,
		Workdir: "/",
	}); err != nil {
		status.PersistenceWarning = appendWarning(status.PersistenceWarning, fmt.Sprintf("同步 BaiduPCS-Go 配置失败: %v", err))
	}
	return AccountStatus(status), nil
}

func (s *AccountService) RestoreSession() (AccountStatus, error) {
	status, err := s.sessions.Restore()
	return AccountStatus(status), err
}

func (s *AccountService) Logout() error {
	return s.sessions.Logout()
}

type AccountInfo struct {
	UID    uint64 `json:"uid"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

func (s *AccountService) ListAccounts() ([]AccountInfo, error) {
	accounts, err := s.accounts.ListAccounts()
	if err != nil {
		return nil, err
	}
	result := make([]AccountInfo, 0, len(accounts))
	for _, account := range accounts {
		result = append(result, AccountInfo{
			UID:    account.UID,
			Name:   account.Name,
			Active: account.Active,
		})
	}
	return result, nil
}

func (s *AccountService) SwitchAccount(uid uint64) (AccountStatus, error) {
	cookie, err := s.accounts.CookieForUID(uid)
	if err != nil {
		return AccountStatus{}, err
	}
	status, err := s.sessions.Activate(cookie)
	if err != nil {
		return AccountStatus(status), err
	}
	if err := s.accounts.SetActive(uid); err != nil {
		status.PersistenceWarning = appendWarning(status.PersistenceWarning, fmt.Sprintf("切换 BaiduPCS-Go 活动账号失败: %v", err))
	}
	return AccountStatus(status), nil
}

func (s *AccountService) DeleteAccount(uid uint64) (AccountStatus, error) {
	nextUID, deletedActive, err := s.accounts.DeleteAccount(uid)
	if err != nil {
		return AccountStatus{}, err
	}
	if !deletedActive {
		return AccountStatus{LoggedIn: true}, nil
	}
	if nextUID == 0 {
		return AccountStatus{}, s.sessions.Logout()
	}

	cookie, err := s.accounts.CookieForUID(nextUID)
	if err != nil {
		_ = s.sessions.Logout()
		return AccountStatus{}, err
	}
	status, err := s.sessions.Activate(cookie)
	if err != nil {
		_ = s.sessions.Logout()
		return AccountStatus{}, err
	}
	return AccountStatus(status), nil
}

func appendWarning(current, warning string) string {
	if current == "" {
		return warning
	}
	return current + "；" + warning
}
