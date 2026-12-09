package app

import (
	"testing"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/session"
)

type transferClient struct {
	link      string
	password  string
	directory string
	collect   bool
}

func (c *transferClient) Quota() (int64, int64, error) { return 100, 10, nil }
func (c *transferClient) Profile() (baidu.Profile, error) {
	return baidu.Profile{UID: 1, Cookies: "BDUSS=test"}, nil
}
func (c *transferClient) ListEntries(string) ([]baidu.Entry, error) {
	return nil, nil
}
func (c *transferClient) ListEntriesPage(string, int, int) (baidu.EntryPage, error) {
	return baidu.EntryPage{}, nil
}
func (c *transferClient) ListRecursiveEntries(string) ([]baidu.Entry, error) {
	return nil, nil
}
func (c *transferClient) SearchEntries(string, string, bool) ([]baidu.Entry, error) {
	return nil, nil
}
func (c *transferClient) EnsureDirectory(string) (bool, error) { return false, nil }
func (c *transferClient) Rename(string, string) error          { return nil }
func (c *transferClient) Remove(string) error                  { return nil }
func (c *transferClient) Move(string, string) error            { return nil }
func (c *transferClient) Share([]string, int) (baidu.ShareInfo, error) {
	return baidu.ShareInfo{}, nil
}
func (c *transferClient) ListShares(int) ([]baidu.ShareRecord, error) { return nil, nil }
func (c *transferClient) CancelShares([]int64) (int, error)           { return 0, nil }
func (c *transferClient) RecycleList(int) ([]baidu.RecycleEntry, error) {
	return nil, nil
}
func (c *transferClient) RecycleRestore([]int64) (int, error) { return 0, nil }
func (c *transferClient) RecycleDelete([]int64) (int, error)  { return 0, nil }
func (c *transferClient) RecycleClear() (int, error)          { return 0, nil }
func (c *transferClient) TransferShare(link, password, directory string, collect bool) (baidu.TransferInfo, error) {
	c.link = link
	c.password = password
	c.directory = directory
	c.collect = collect
	return baidu.TransferInfo{Name: "资料等文件", Path: "/目标/资料等文件"}, nil
}

func newTransferTestService(t *testing.T) (*TransferService, *transferClient) {
	t.Helper()
	client := &transferClient{}
	manager := session.NewManager(
		func(string) baidu.Client { return client },
		&session.MemoryStore{},
	)
	if _, err := manager.Activate("BDUSS=test"); err != nil {
		t.Fatal(err)
	}
	return NewTransferService(manager), client
}

func TestTransferServiceTransfersShareToTargetDirectory(t *testing.T) {
	service, client := newTransferTestService(t)

	result, err := service.TransferShare(
		"通过网盘分享：https://pan.baidu.com/s/1test?pwd=a1b2",
		"",
		"/目标",
		true,
	)
	if err != nil {
		t.Fatal(err)
	}
	if client.link == "" || client.password != "" || client.directory != "/目标" || !client.collect {
		t.Fatalf(
			"transfer = link:%q password:%q directory:%q collect:%v",
			client.link,
			client.password,
			client.directory,
			client.collect,
		)
	}
	if result.Name != "资料等文件" || result.Path != "/目标/资料等文件" {
		t.Fatalf("result = %#v", result)
	}
}

func TestTransferServiceRejectsEmptyLink(t *testing.T) {
	service, _ := newTransferTestService(t)

	if _, err := service.TransferShare("  ", "", "/目标", false); err == nil {
		t.Fatal("expected empty share link to fail")
	}
}
