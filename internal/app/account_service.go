package app

import "github.com/anAI9527/baidupanTools/internal/session"

type AccountStatus struct {
	LoggedIn           bool   `json:"loggedIn"`
	Quota              int64  `json:"quota"`
	Used               int64  `json:"used"`
	PersistenceWarning string `json:"persistenceWarning"`
}

type AccountService struct {
	sessions *session.Manager
}

func NewAccountService(manager *session.Manager) *AccountService {
	return &AccountService{sessions: manager}
}

func (s *AccountService) Login(cookie string, remember bool) (AccountStatus, error) {
	status, err := s.sessions.Activate(cookie, remember)
	return AccountStatus(status), err
}

func (s *AccountService) RestoreSession() (AccountStatus, error) {
	status, err := s.sessions.Restore()
	return AccountStatus(status), err
}

func (s *AccountService) Logout() error {
	return s.sessions.Logout()
}
