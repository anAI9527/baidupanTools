package app

import (
	"testing"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/session"
)

type recycleClient struct {
	listPage      int
	restored      []int64
	deleted       []int64
	cleared       bool
	restoredCount int
	clearedCount  int
}

func (c *recycleClient) Quota() (int64, int64, error) { return 100, 10, nil }
func (c *recycleClient) Profile() (baidu.Profile, error) {
	return baidu.Profile{UID: 1, Cookies: "BDUSS=test"}, nil
}
func (c *recycleClient) ListEntries(string) ([]baidu.Entry, error) {
	return nil, nil
}
func (c *recycleClient) ListEntriesPage(string, int, int) (baidu.EntryPage, error) {
	return baidu.EntryPage{}, nil
}
func (c *recycleClient) ListRecursiveEntries(string) ([]baidu.Entry, error) {
	return nil, nil
}
func (c *recycleClient) SearchEntries(string, string, bool) ([]baidu.Entry, error) {
	return nil, nil
}
func (c *recycleClient) EnsureDirectory(string) (bool, error) { return false, nil }
func (c *recycleClient) Rename(string, string) error          { return nil }
func (c *recycleClient) Remove(string) error                  { return nil }
func (c *recycleClient) Move(string, string) error            { return nil }
func (c *recycleClient) Share([]string, int) (baidu.ShareInfo, error) {
	return baidu.ShareInfo{}, nil
}
func (c *recycleClient) ListShares(int) ([]baidu.ShareRecord, error) { return nil, nil }
func (c *recycleClient) CancelShares([]int64) (int, error)           { return 0, nil }
func (c *recycleClient) TransferShare(string, string, string, bool) (baidu.TransferInfo, error) {
	return baidu.TransferInfo{}, nil
}
func (c *recycleClient) RecycleList(page int) ([]baidu.RecycleEntry, error) {
	c.listPage = page
	return []baidu.RecycleEntry{{FsID: 11, Name: "old.txt", Path: "/old.txt"}}, nil
}
func (c *recycleClient) RecycleRestore(ids []int64) (int, error) {
	c.restored = append([]int64(nil), ids...)
	return c.restoredCount, nil
}
func (c *recycleClient) RecycleDelete(ids []int64) (int, error) {
	c.deleted = append([]int64(nil), ids...)
	return len(ids), nil
}
func (c *recycleClient) RecycleClear() (int, error) {
	c.cleared = true
	return c.clearedCount, nil
}

func newRecycleTestService(t *testing.T) (*RecycleService, *recycleClient) {
	t.Helper()
	client := &recycleClient{restoredCount: 2, clearedCount: 3}
	manager := session.NewManager(
		func(string) baidu.Client { return client },
		&session.MemoryStore{},
	)
	if _, err := manager.Activate("BDUSS=test"); err != nil {
		t.Fatal(err)
	}
	return NewRecycleService(manager), client
}

func TestRecycleServiceListsRequestedPage(t *testing.T) {
	service, client := newRecycleTestService(t)

	page, err := service.ListRecycle(2)
	if err != nil {
		t.Fatal(err)
	}
	if client.listPage != 2 || len(page.Entries) != 1 || page.Entries[0].FsID != 11 {
		t.Fatalf("page = %#v, requested page = %d", page, client.listPage)
	}
}

func TestRecycleServiceRestoresSelectedIDs(t *testing.T) {
	service, client := newRecycleTestService(t)

	count, err := service.RestoreRecycle([]int64{11, 12})
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 || len(client.restored) != 2 || client.restored[1] != 12 {
		t.Fatalf("count = %d, restored = %#v", count, client.restored)
	}
}

func TestRecycleServiceRejectsEmptyRestoreSelection(t *testing.T) {
	service, _ := newRecycleTestService(t)

	if _, err := service.RestoreRecycle(nil); err == nil {
		t.Fatal("expected empty restore selection to fail")
	}
}

func TestRecycleServiceDeletesAndClears(t *testing.T) {
	service, client := newRecycleTestService(t)

	deleted, err := service.DeleteRecycle([]int64{21})
	if err != nil {
		t.Fatal(err)
	}
	cleared, err := service.ClearRecycle()
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 1 || len(client.deleted) != 1 || !client.cleared || cleared != 3 {
		t.Fatalf("deleted = %d, deleted IDs = %#v, cleared = %d, clear called = %v", deleted, client.deleted, cleared, client.cleared)
	}
}
