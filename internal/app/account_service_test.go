package app

import (
	"testing"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/session"
)

type quotaClient struct{}

func (quotaClient) Quota() (int64, int64, error)              { return 100, 10, nil }
func (quotaClient) ListEntries(string) ([]baidu.Entry, error) { return nil, nil }
func (quotaClient) Rename(string, string) error               { return nil }

func TestAccountServiceLoginRestoreLogout(t *testing.T) {
	store := &session.MemoryStore{}
	service := NewAccountService(session.NewManager(func(string) baidu.Client { return quotaClient{} }, store))

	status, err := service.Login("BDUSS=test", true)
	if err != nil || !status.LoggedIn || store.Value == "" {
		t.Fatalf("Login = %#v, %v", status, err)
	}

	restored, err := service.RestoreSession()
	if err != nil || !restored.LoggedIn {
		t.Fatalf("RestoreSession = %#v, %v", restored, err)
	}

	if err := service.Logout(); err != nil || store.Value != "" {
		t.Fatalf("Logout = %v, value = %q", err, store.Value)
	}
}

func TestAccountServiceRejectsEmptyCookie(t *testing.T) {
	service := NewAccountService(session.NewManager(
		func(string) baidu.Client { return quotaClient{} },
		&session.MemoryStore{},
	))
	if _, err := service.Login("   ", false); err == nil {
		t.Fatal("Login should reject an empty cookie")
	}
}
