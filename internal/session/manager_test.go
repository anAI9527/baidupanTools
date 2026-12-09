package session

import (
	"testing"

	"github.com/anAI9527/baidupanTools/internal/baidu"
)

type fakeClient struct{}

func (fakeClient) Quota() (int64, int64, error) { return 100, 10, nil }
func (fakeClient) Profile() (baidu.Profile, error) {
	return baidu.Profile{UID: 1, Cookies: "BDUSS=test"}, nil
}
func (fakeClient) ListEntries(string) ([]baidu.Entry, error) { return nil, nil }
func (fakeClient) ListEntriesPage(string, int, int) (baidu.EntryPage, error) {
	return baidu.EntryPage{}, nil
}
func (fakeClient) ListRecursiveEntries(string) ([]baidu.Entry, error)        { return nil, nil }
func (fakeClient) SearchEntries(string, string, bool) ([]baidu.Entry, error) { return nil, nil }
func (fakeClient) EnsureDirectory(string) (bool, error)                      { return false, nil }
func (fakeClient) Rename(string, string) error                               { return nil }
func (fakeClient) Remove(string) error                                       { return nil }
func (fakeClient) Move(string, string) error                                 { return nil }
func (fakeClient) Share([]string, int) (baidu.ShareInfo, error)              { return baidu.ShareInfo{}, nil }
func (fakeClient) ListShares(int) ([]baidu.ShareRecord, error)               { return nil, nil }
func (fakeClient) CancelShares([]int64) (int, error)                         { return 0, nil }
func (fakeClient) TransferShare(string, string, string, bool) (baidu.TransferInfo, error) {
	return baidu.TransferInfo{}, nil
}
func (fakeClient) RecycleList(int) ([]baidu.RecycleEntry, error) { return nil, nil }
func (fakeClient) RecycleRestore([]int64) (int, error)           { return 0, nil }
func (fakeClient) RecycleDelete([]int64) (int, error)            { return 0, nil }
func (fakeClient) RecycleClear() (int, error)                    { return 0, nil }

func TestMemoryStore(t *testing.T) {
	store := &MemoryStore{}
	if _, err := store.Load(); err == nil {
		t.Fatal("empty store should return an error")
	}
	if err := store.Save("BDUSS=test"); err != nil {
		t.Fatal(err)
	}
	value, err := store.Load()
	if err != nil || value != "BDUSS=test" {
		t.Fatalf("Load = %q, %v", value, err)
	}
	if err := store.Delete(); err != nil || store.Value != "" {
		t.Fatalf("Delete = %v, value = %q", err, store.Value)
	}
}

func TestManagerActivateRestoreAndLogout(t *testing.T) {
	store := &MemoryStore{}
	manager := NewManager(func(string) baidu.Client { return fakeClient{} }, store)

	status, err := manager.Activate(" BDUSS=test ")
	if err != nil || !status.LoggedIn || status.Quota != 100 || status.Used != 10 {
		t.Fatalf("Activate = %#v, %v", status, err)
	}
	if store.Value != "BDUSS=test" {
		t.Fatalf("stored cookie = %q", store.Value)
	}
	if _, err := manager.Current(); err != nil {
		t.Fatal(err)
	}

	restored, err := manager.Restore()
	if err != nil || !restored.LoggedIn {
		t.Fatalf("Restore = %#v, %v", restored, err)
	}

	if err := manager.Logout(); err != nil || store.Value != "" {
		t.Fatalf("Logout = %v, value = %q", err, store.Value)
	}
	if _, err := manager.Current(); err == nil {
		t.Fatal("Current should fail after logout")
	}
}
