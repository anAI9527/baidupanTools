package app

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/session"
)

type quotaClient struct{}

func (quotaClient) Quota() (int64, int64, error) { return 100, 10, nil }
func (quotaClient) Profile() (baidu.Profile, error) {
	return baidu.Profile{UID: 1, Cookies: "BDUSS=test"}, nil
}
func (quotaClient) ListEntries(string) ([]baidu.Entry, error) { return nil, nil }
func (quotaClient) ListEntriesPage(string, int, int) (baidu.EntryPage, error) {
	return baidu.EntryPage{}, nil
}
func (quotaClient) ListRecursiveEntries(string) ([]baidu.Entry, error)        { return nil, nil }
func (quotaClient) SearchEntries(string, string, bool) ([]baidu.Entry, error) { return nil, nil }
func (quotaClient) EnsureDirectory(string) (bool, error)                      { return false, nil }
func (quotaClient) Rename(string, string) error                               { return nil }
func (quotaClient) Remove(string) error                                       { return nil }
func (quotaClient) Move(string, string) error                                 { return nil }
func (quotaClient) Share([]string, int) (baidu.ShareInfo, error)              { return baidu.ShareInfo{}, nil }
func (quotaClient) ListShares(int) ([]baidu.ShareRecord, error)               { return nil, nil }
func (quotaClient) CancelShares([]int64) (int, error)                         { return 0, nil }
func (quotaClient) TransferShare(string, string, string, bool) (baidu.TransferInfo, error) {
	return baidu.TransferInfo{}, nil
}
func (quotaClient) RecycleList(int) ([]baidu.RecycleEntry, error) { return nil, nil }
func (quotaClient) RecycleRestore([]int64) (int, error)           { return 0, nil }
func (quotaClient) RecycleDelete([]int64) (int, error)            { return 0, nil }
func (quotaClient) RecycleClear() (int, error)                    { return 0, nil }

func TestAccountServiceLoginRestoreLogout(t *testing.T) {
	store := &session.MemoryStore{}
	service := NewAccountService(session.NewManager(func(string) baidu.Client { return quotaClient{} }, store))

	status, err := service.Login("BDUSS=test")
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
	if _, err := service.Login("   "); err == nil {
		t.Fatal("Login should reject an empty cookie")
	}
}

type profileClient struct {
	cookie string
}

func (c profileClient) Quota() (int64, int64, error) { return 100, 10, nil }
func (c profileClient) Profile() (baidu.Profile, error) {
	uid := int64(1)
	if strings.Contains(c.cookie, "second") {
		uid = 2
	}
	return baidu.Profile{
		UID:     uid,
		BDUSS:   "bduss-" + string(rune('0'+uid)),
		STOKEN:  "stoken-" + string(rune('0'+uid)),
		Cookies: c.cookie,
	}, nil
}
func (profileClient) ListEntries(string) ([]baidu.Entry, error) { return nil, nil }
func (profileClient) ListEntriesPage(string, int, int) (baidu.EntryPage, error) {
	return baidu.EntryPage{}, nil
}
func (profileClient) ListRecursiveEntries(string) ([]baidu.Entry, error)        { return nil, nil }
func (profileClient) SearchEntries(string, string, bool) ([]baidu.Entry, error) { return nil, nil }
func (profileClient) EnsureDirectory(string) (bool, error)                      { return false, nil }
func (profileClient) Rename(string, string) error                               { return nil }
func (profileClient) Remove(string) error                                       { return nil }
func (profileClient) Move(string, string) error                                 { return nil }
func (profileClient) Share([]string, int) (baidu.ShareInfo, error)              { return baidu.ShareInfo{}, nil }
func (profileClient) ListShares(int) ([]baidu.ShareRecord, error)               { return nil, nil }
func (profileClient) CancelShares([]int64) (int, error)                         { return 0, nil }
func (profileClient) TransferShare(string, string, string, bool) (baidu.TransferInfo, error) {
	return baidu.TransferInfo{}, nil
}
func (profileClient) RecycleList(int) ([]baidu.RecycleEntry, error) { return nil, nil }
func (profileClient) RecycleRestore([]int64) (int, error)           { return 0, nil }
func (profileClient) RecycleDelete([]int64) (int, error)            { return 0, nil }
func (profileClient) RecycleClear() (int, error)                    { return 0, nil }

func TestAccountServiceSyncsAndSwitchesUsers(t *testing.T) {
	repo := session.NewBaiduPCSConfigStore(filepath.Join(t.TempDir(), "pcs_config.json"))
	store := &session.MemoryStore{}
	manager := session.NewManager(
		func(cookie string) baidu.Client { return profileClient{cookie: cookie} },
		store,
	)
	service := NewAccountServiceWithConfig(manager, repo)

	if _, err := service.Login("BDUSS=first; STOKEN=first"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Login("BDUSS=second; STOKEN=second"); err != nil {
		t.Fatal(err)
	}
	accounts, err := service.ListAccounts()
	if err != nil || len(accounts) != 2 || accounts[1].UID != 2 || !accounts[1].Active {
		t.Fatalf("accounts = %#v, %v", accounts, err)
	}

	status, err := service.SwitchAccount(1)
	if err != nil || !status.LoggedIn {
		t.Fatalf("SwitchAccount = %#v, %v", status, err)
	}
	accounts, err = service.ListAccounts()
	if err != nil || !accounts[0].Active {
		t.Fatalf("accounts after switch = %#v, %v", accounts, err)
	}
}

func TestAccountServiceDeleteAccountSwitchesOrLogsOut(t *testing.T) {
	repo := session.NewBaiduPCSConfigStore(filepath.Join(t.TempDir(), "pcs_config.json"))
	if err := repo.Upsert(session.AccountCredential{
		UID: 1, BDUSS: "first", Cookies: "BDUSS=first",
	}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Upsert(session.AccountCredential{
		UID: 2, BDUSS: "second", Cookies: "BDUSS=second",
	}); err != nil {
		t.Fatal(err)
	}

	lastCookie := ""
	manager := session.NewManager(
		func(cookie string) baidu.Client {
			lastCookie = cookie
			return profileClient{cookie: cookie}
		},
		&session.MemoryStore{},
	)
	service := NewAccountServiceWithConfig(manager, repo)
	if _, err := service.SwitchAccount(2); err != nil {
		t.Fatal(err)
	}

	status, err := service.DeleteAccount(2)
	if err != nil || !status.LoggedIn {
		t.Fatalf("DeleteAccount(active) = %#v, %v", status, err)
	}
	if lastCookie != "BDUSS=first" {
		t.Fatalf("active cookie = %q; want remaining account", lastCookie)
	}
	accounts, err := service.ListAccounts()
	if err != nil || len(accounts) != 1 || !accounts[0].Active {
		t.Fatalf("accounts = %#v, %v", accounts, err)
	}

	status, err = service.DeleteAccount(1)
	if err != nil || status.LoggedIn {
		t.Fatalf("DeleteAccount(last) = %#v, %v", status, err)
	}
	accounts, err = service.ListAccounts()
	if err != nil || len(accounts) != 0 {
		t.Fatalf("accounts after last delete = %#v, %v", accounts, err)
	}
}
