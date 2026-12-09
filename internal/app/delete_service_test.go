package app

import (
	"testing"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/deleter"
	"github.com/anAI9527/baidupanTools/internal/session"
)

type deleteClient struct {
	removed []string
}

func (c *deleteClient) Quota() (int64, int64, error) { return 100, 10, nil }
func (c *deleteClient) Profile() (baidu.Profile, error) {
	return baidu.Profile{UID: 1, Cookies: "BDUSS=test"}, nil
}
func (c *deleteClient) ListEntries(string) ([]baidu.Entry, error) {
	return []baidu.Entry{
		{Name: "a.tmp", Path: "/资料/a.tmp"},
		{Name: "b.txt", Path: "/资料/b.txt"},
		{Name: "dir.tmp", Path: "/资料/dir.tmp", IsDir: true},
	}, nil
}
func (c *deleteClient) ListEntriesPage(string, int, int) (baidu.EntryPage, error) {
	return baidu.EntryPage{}, nil
}
func (c *deleteClient) ListRecursiveEntries(string) ([]baidu.Entry, error) {
	return []baidu.Entry{
		{Name: "root.tmp", Path: "/资料/root.tmp"},
		{Name: "sub.tmp", Path: "/资料/sub.tmp", IsDir: true},
		{Name: "nested.log", Path: "/资料/sub.tmp/nested.log"},
		{Name: "nested.tmp", Path: "/资料/sub.tmp/nested.tmp"},
	}, nil
}
func (c *deleteClient) SearchEntries(string, string, bool) ([]baidu.Entry, error) {
	return nil, nil
}
func (c *deleteClient) EnsureDirectory(string) (bool, error) { return false, nil }
func (c *deleteClient) Rename(string, string) error          { return nil }
func (c *deleteClient) Remove(path string) error {
	c.removed = append(c.removed, path)
	return nil
}
func (c *deleteClient) Move(string, string) error { return nil }
func (c *deleteClient) Share([]string, int) (baidu.ShareInfo, error) {
	return baidu.ShareInfo{}, nil
}
func (c *deleteClient) ListShares(int) ([]baidu.ShareRecord, error) { return nil, nil }
func (c *deleteClient) CancelShares([]int64) (int, error)           { return 0, nil }
func (c *deleteClient) TransferShare(string, string, string, bool) (baidu.TransferInfo, error) {
	return baidu.TransferInfo{}, nil
}
func (c *deleteClient) RecycleList(int) ([]baidu.RecycleEntry, error) { return nil, nil }
func (c *deleteClient) RecycleRestore([]int64) (int, error)           { return 0, nil }
func (c *deleteClient) RecycleDelete([]int64) (int, error)            { return 0, nil }
func (c *deleteClient) RecycleClear() (int, error)                    { return 0, nil }

func newDeleteTestService(t *testing.T) (*DeleteService, *deleteClient) {
	t.Helper()
	client := &deleteClient{}
	manager := session.NewManager(
		func(string) baidu.Client { return client },
		&session.MemoryStore{},
	)
	if _, err := manager.Activate("BDUSS=test"); err != nil {
		t.Fatal(err)
	}
	return NewDeleteService(manager), client
}

func TestDeleteServicePreviewCurrentDirectory(t *testing.T) {
	service, _ := newDeleteTestService(t)
	preview, err := service.PreviewDelete("/资料", deleter.ModeSuffix, "tmp", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Items) != 1 || preview.Items[0].Name != "a.tmp" {
		t.Fatalf("preview = %#v", preview)
	}
}

func TestDeleteServiceRecursivePreview(t *testing.T) {
	service, _ := newDeleteTestService(t)
	preview, err := service.PreviewDelete("/资料", deleter.ModeRegex, `\.(tmp|log)$`, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Items) != 3 {
		t.Fatalf("items = %#v", preview.Items)
	}
}

func TestDeleteServiceExecute(t *testing.T) {
	service, client := newDeleteTestService(t)
	result, err := service.ExecuteDelete("/资料", deleter.ModeSuffix, ".tmp", true, false, []string{
		"/资料/root.tmp",
		"/资料/sub.tmp/nested.tmp",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.SuccessCount != 2 || len(client.removed) != 2 {
		t.Fatalf("result = %#v, removed = %#v", result, client.removed)
	}
}

func TestDeleteServiceIncludesDirectories(t *testing.T) {
	service, _ := newDeleteTestService(t)
	preview, err := service.PreviewDelete("/资料", deleter.ModeSuffix, ".tmp", true, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Items) != 2 || !preview.Items[1].IsDir || preview.Items[1].Path != "/资料/sub.tmp" {
		t.Fatalf("items = %#v", preview.Items)
	}
}

func TestDeleteServiceDeletesSelectedDirectory(t *testing.T) {
	service, client := newDeleteTestService(t)
	result, err := service.ExecuteDelete("/资料", deleter.ModeSuffix, ".tmp", true, true, []string{"/资料/sub.tmp"})
	if err != nil {
		t.Fatal(err)
	}
	if result.SuccessCount != 1 || len(client.removed) != 1 || client.removed[0] != "/资料/sub.tmp" {
		t.Fatalf("result = %#v, removed = %#v", result, client.removed)
	}
}
