package app

import (
	"testing"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/session"
)

type shareManagementClient struct {
	listPage         int
	listedPages      []int
	pages            map[int][]baidu.ShareRecord
	canceledShareIDs []int64
}

func (c *shareManagementClient) Quota() (int64, int64, error) { return 100, 10, nil }
func (c *shareManagementClient) Profile() (baidu.Profile, error) {
	return baidu.Profile{UID: 1, Cookies: "BDUSS=test"}, nil
}
func (c *shareManagementClient) ListEntries(string) ([]baidu.Entry, error) {
	return nil, nil
}
func (c *shareManagementClient) ListEntriesPage(string, int, int) (baidu.EntryPage, error) {
	return baidu.EntryPage{}, nil
}
func (c *shareManagementClient) ListRecursiveEntries(string) ([]baidu.Entry, error) {
	return nil, nil
}
func (c *shareManagementClient) SearchEntries(string, string, bool) ([]baidu.Entry, error) {
	return nil, nil
}
func (c *shareManagementClient) EnsureDirectory(string) (bool, error) { return false, nil }
func (c *shareManagementClient) Rename(string, string) error          { return nil }
func (c *shareManagementClient) Remove(string) error                  { return nil }
func (c *shareManagementClient) Move(string, string) error            { return nil }
func (c *shareManagementClient) Share([]string, int) (baidu.ShareInfo, error) {
	return baidu.ShareInfo{}, nil
}
func (c *shareManagementClient) TransferShare(string, string, string, bool) (baidu.TransferInfo, error) {
	return baidu.TransferInfo{}, nil
}
func (c *shareManagementClient) RecycleList(int) ([]baidu.RecycleEntry, error) {
	return nil, nil
}
func (c *shareManagementClient) RecycleRestore([]int64) (int, error) { return 0, nil }
func (c *shareManagementClient) RecycleDelete([]int64) (int, error)  { return 0, nil }
func (c *shareManagementClient) RecycleClear() (int, error)          { return 0, nil }
func (c *shareManagementClient) ListShares(page int) ([]baidu.ShareRecord, error) {
	c.listPage = page
	c.listedPages = append(c.listedPages, page)
	if c.pages != nil {
		return c.pages[page], nil
	}
	return []baidu.ShareRecord{{
		ShareID:    21,
		Link:       "https://pan.baidu.com/s/1abc",
		Shortlink:  "1abc",
		Path:       "/资料/报告.pdf",
		Public:     true,
		ExpireTime: 3600,
		ViewCount:  5,
	}}, nil
}
func (c *shareManagementClient) CancelShares(shareIDs []int64) (int, error) {
	c.canceledShareIDs = append([]int64(nil), shareIDs...)
	return len(shareIDs), nil
}

func newShareTestService(t *testing.T) (*ShareService, *shareManagementClient) {
	t.Helper()
	client := &shareManagementClient{}
	manager := session.NewManager(
		func(string) baidu.Client { return client },
		&session.MemoryStore{},
	)
	if _, err := manager.Activate("BDUSS=test"); err != nil {
		t.Fatal(err)
	}
	return NewShareService(manager), client
}

func TestShareServiceListsRequestedPage(t *testing.T) {
	service, client := newShareTestService(t)

	page, err := service.ListShares(2)
	if err != nil {
		t.Fatal(err)
	}
	if client.listPage != 2 || len(page.Items) != 1 {
		t.Fatalf("page = %#v, requested page = %d", page, client.listPage)
	}
	item := page.Items[0]
	if item.ShareID != 21 || item.Link != "https://pan.baidu.com/s/1abc" || item.ViewCount != 5 {
		t.Fatalf("item = %#v", item)
	}
}

func TestShareServiceCancelsSelectedShareIDs(t *testing.T) {
	service, client := newShareTestService(t)

	canceled, err := service.CancelShares([]int64{21, 22})
	if err != nil {
		t.Fatal(err)
	}
	if canceled != 2 || len(client.canceledShareIDs) != 2 || client.canceledShareIDs[1] != 22 {
		t.Fatalf("canceled = %d, IDs = %#v", canceled, client.canceledShareIDs)
	}
}

func TestShareServiceRejectsEmptyCancelSelection(t *testing.T) {
	service, _ := newShareTestService(t)

	if _, err := service.CancelShares(nil); err == nil {
		t.Fatal("expected empty share selection to fail")
	}
}

func TestShareServiceFindsExpiredSharesAcrossPages(t *testing.T) {
	service, client := newShareTestService(t)
	client.pages = map[int][]baidu.ShareRecord{
		1: {
			{ShareID: 31},
			{ShareID: 32, Expired: true},
		},
		2: {
			{ShareID: 32, Expired: true},
			{ShareID: 33, ExpireTime: -60},
		},
		3: {},
	}

	ids, err := service.FindExpiredShares()
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] != 32 || ids[1] != 33 {
		t.Fatalf("expired IDs = %#v", ids)
	}
	if len(client.listedPages) != 3 {
		t.Fatalf("listed pages = %#v", client.listedPages)
	}
}

func TestShareServiceStopsExpiredScanWhenPageRepeats(t *testing.T) {
	service, client := newShareTestService(t)
	client.pages = map[int][]baidu.ShareRecord{
		1: {{ShareID: 41, Expired: true}},
		2: {{ShareID: 41, Expired: true}},
	}

	ids, err := service.FindExpiredShares()
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 1 || ids[0] != 41 {
		t.Fatalf("expired IDs = %#v", ids)
	}
	if len(client.listedPages) != 2 {
		t.Fatalf("listed pages = %#v", client.listedPages)
	}
}

func TestShareServiceReturnsNoExpiredSharesForActiveShares(t *testing.T) {
	service, client := newShareTestService(t)
	client.pages = map[int][]baidu.ShareRecord{
		1: {{ShareID: 51, ExpireTime: 3600}},
		2: {},
	}

	ids, err := service.FindExpiredShares()
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 0 {
		t.Fatalf("expired IDs = %#v", ids)
	}
}
