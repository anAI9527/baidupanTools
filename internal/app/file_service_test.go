package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/session"
)

type fileManagementClient struct {
	renamed       [][2]string
	removed       []string
	moved         [][2]string
	ensuredDirs   []string
	sharedPaths   []string
	sharedPeriod  int
	searchKeyword string
	searchRecurse bool
}

func (c *fileManagementClient) Quota() (int64, int64, error) { return 100, 10, nil }
func (c *fileManagementClient) Profile() (baidu.Profile, error) {
	return baidu.Profile{UID: 1, Cookies: "BDUSS=test"}, nil
}
func (c *fileManagementClient) ListEntries(string) ([]baidu.Entry, error) {
	return []baidu.Entry{{Name: "a.txt", Path: "/资料/a.txt"}}, nil
}
func (c *fileManagementClient) ListEntriesPage(string, int, int) (baidu.EntryPage, error) {
	return baidu.EntryPage{
		Entries: []baidu.Entry{{Name: "a.txt", Path: "/资料/a.txt"}},
		Page:    1,
		HasMore: false,
	}, nil
}
func (c *fileManagementClient) ListRecursiveEntries(string) ([]baidu.Entry, error) {
	return []baidu.Entry{
		{Name: "a.txt", Path: "/资料/a.txt"},
		{Name: "sub", Path: "/资料/sub", IsDir: true},
		{Name: "b.log", Path: "/资料/sub/b.log"},
	}, nil
}
func (c *fileManagementClient) Rename(from, to string) error {
	c.renamed = append(c.renamed, [2]string{from, to})
	return nil
}
func (c *fileManagementClient) Remove(path string) error {
	c.removed = append(c.removed, path)
	return nil
}
func (c *fileManagementClient) SearchEntries(_, keyword string, recursive bool) ([]baidu.Entry, error) {
	c.searchKeyword = keyword
	c.searchRecurse = recursive
	return []baidu.Entry{{Name: "match.txt", Path: "/资料/match.txt"}}, nil
}
func (c *fileManagementClient) EnsureDirectory(path string) (bool, error) {
	c.ensuredDirs = append(c.ensuredDirs, path)
	return true, nil
}
func (c *fileManagementClient) Move(from, to string) error {
	c.moved = append(c.moved, [2]string{from, to})
	return nil
}
func (c *fileManagementClient) Share(paths []string, period int) (baidu.ShareInfo, error) {
	c.sharedPaths = append([]string(nil), paths...)
	c.sharedPeriod = period
	return baidu.ShareInfo{Link: "https://pan.baidu.com/s/test", Password: "abcd", ShareID: 9}, nil
}
func (c *fileManagementClient) ListShares(int) ([]baidu.ShareRecord, error) { return nil, nil }
func (c *fileManagementClient) CancelShares([]int64) (int, error)           { return 0, nil }
func (c *fileManagementClient) TransferShare(string, string, string, bool) (baidu.TransferInfo, error) {
	return baidu.TransferInfo{}, nil
}
func (c *fileManagementClient) RecycleList(int) ([]baidu.RecycleEntry, error) { return nil, nil }
func (c *fileManagementClient) RecycleRestore([]int64) (int, error)           { return 0, nil }
func (c *fileManagementClient) RecycleDelete([]int64) (int, error)            { return 0, nil }
func (c *fileManagementClient) RecycleClear() (int, error)                    { return 0, nil }

func newFileTestService(t *testing.T) (*FileService, *fileManagementClient) {
	t.Helper()
	client := &fileManagementClient{}
	manager := session.NewManager(
		func(string) baidu.Client { return client },
		&session.MemoryStore{},
	)
	if _, err := manager.Activate("BDUSS=test"); err != nil {
		t.Fatal(err)
	}
	return NewFileService(manager), client
}

func TestFileServiceSearch(t *testing.T) {
	service, client := newFileTestService(t)
	entries, err := service.SearchFiles("/资料", "match", true)
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries = %#v, %v", entries, err)
	}
	if client.searchKeyword != "match" || !client.searchRecurse {
		t.Fatalf("search = %q recursive=%v", client.searchKeyword, client.searchRecurse)
	}
}

func TestFileServiceRenameMoveDeleteShare(t *testing.T) {
	service, client := newFileTestService(t)
	if err := service.RenameEntry("/资料/a.txt", "b.txt"); err != nil {
		t.Fatal(err)
	}
	moveResult, err := service.MoveSelected([]string{"/资料/a.txt"}, "/目标")
	if err != nil || moveResult.SuccessCount != 1 {
		t.Fatalf("move = %#v, %v", moveResult, err)
	}
	deleteResult, err := service.DeleteSelected([]string{"/资料/a.txt"})
	if err != nil || deleteResult.SuccessCount != 1 {
		t.Fatalf("delete = %#v, %v", deleteResult, err)
	}
	share, err := service.ShareSelected([]string{"/资料/a.txt"}, 7)
	if err != nil || share.Link == "" || client.sharedPeriod != 7 {
		t.Fatalf("share = %#v, %v", share, err)
	}
	if len(client.renamed) != 1 || len(client.moved) != 1 || len(client.removed) != 1 {
		t.Fatalf("calls: renamed=%#v moved=%#v removed=%#v", client.renamed, client.moved, client.removed)
	}
}

func TestFileServiceExportNames(t *testing.T) {
	service, _ := newFileTestService(t)
	destination := filepath.Join(t.TempDir(), "names.txt")
	count, err := service.ExportNames("/资料", true, true, destination)
	if err != nil || count != 2 {
		t.Fatalf("count = %d, %v", count, err)
	}
	data, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "/资料/a.txt\n/资料/sub/b.log\n" {
		t.Fatalf("data = %q", data)
	}
}

func TestFileServiceExportBaseNames(t *testing.T) {
	service, _ := newFileTestService(t)
	destination := filepath.Join(t.TempDir(), "names.txt")
	if _, err := service.ExportNames("/资料", false, true, destination); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "/资料/") {
		t.Fatalf("expected base names, got %q", data)
	}
}
