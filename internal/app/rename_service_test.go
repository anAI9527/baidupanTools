package app

import (
	"testing"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/renamer"
	"github.com/anAI9527/baidupanTools/internal/session"
)

type renameClient struct {
	renamed [][2]string
}

func (c *renameClient) Quota() (int64, int64, error) {
	return 100, 10, nil
}

func (c *renameClient) Profile() (baidu.Profile, error) {
	return baidu.Profile{UID: 1, Cookies: "BDUSS=test"}, nil
}

func (c *renameClient) ListEntriesPage(string, int, int) (baidu.EntryPage, error) {
	return baidu.EntryPage{
		Entries: []baidu.Entry{{Name: "first.txt", Path: "/资料/first.txt"}},
		Page:    1,
		HasMore: true,
	}, nil
}

func (c *renameClient) ListRecursiveEntries(string) ([]baidu.Entry, error) { return nil, nil }
func (c *renameClient) SearchEntries(string, string, bool) ([]baidu.Entry, error) {
	return nil, nil
}
func (c *renameClient) EnsureDirectory(string) (bool, error) { return false, nil }

func (c *renameClient) ListEntries(string) ([]baidu.Entry, error) {
	return []baidu.Entry{
		{Name: "old-a.txt", Path: "/资料/old-a.txt"},
		{Name: "old-b.txt", Path: "/资料/old-b.txt"},
		{Name: "folder", Path: "/资料/folder", IsDir: true},
	}, nil
}

func (c *renameClient) Rename(from, to string) error {
	c.renamed = append(c.renamed, [2]string{from, to})
	return nil
}

func (c *renameClient) Remove(string) error       { return nil }
func (c *renameClient) Move(string, string) error { return nil }
func (c *renameClient) Share([]string, int) (baidu.ShareInfo, error) {
	return baidu.ShareInfo{}, nil
}
func (c *renameClient) ListShares(int) ([]baidu.ShareRecord, error) { return nil, nil }
func (c *renameClient) CancelShares([]int64) (int, error)           { return 0, nil }
func (c *renameClient) TransferShare(string, string, string, bool) (baidu.TransferInfo, error) {
	return baidu.TransferInfo{}, nil
}
func (c *renameClient) RecycleList(int) ([]baidu.RecycleEntry, error) { return nil, nil }
func (c *renameClient) RecycleRestore([]int64) (int, error)           { return 0, nil }
func (c *renameClient) RecycleDelete([]int64) (int, error)            { return 0, nil }
func (c *renameClient) RecycleClear() (int, error)                    { return 0, nil }

func TestRenameServiceListPreviewAndExecute(t *testing.T) {
	client := &renameClient{}
	manager := session.NewManager(
		func(string) baidu.Client { return client },
		&session.MemoryStore{},
	)
	if _, err := manager.Activate("BDUSS=test"); err != nil {
		t.Fatal(err)
	}
	service := NewRenameService(manager)

	entries, err := service.ListEntries("/资料")
	if err != nil || len(entries) != 3 {
		t.Fatalf("ListEntries = %#v, %v", entries, err)
	}

	rule := renamer.Rule{
		MatchMode:   renamer.MatchLiteral,
		Scope:       renamer.ScopeStem,
		Pattern:     "old",
		Replacement: "new",
	}
	preview, err := service.PreviewRename("/资料", rule)
	if err != nil || preview.ReadyCount != 2 {
		t.Fatalf("PreviewRename = %#v, %v", preview, err)
	}

	result, err := service.ExecuteRename("/资料", rule, renamer.ConflictPolicyRejectAll)
	if err != nil || result.SuccessCount != 2 || len(client.renamed) != 2 {
		t.Fatalf("ExecuteRename = %#v, %v, renamed = %#v", result, err, client.renamed)
	}
}

func TestRenameServiceRequiresLogin(t *testing.T) {
	manager := session.NewManager(
		func(string) baidu.Client { return &renameClient{} },
		&session.MemoryStore{},
	)
	service := NewRenameService(manager)
	if _, err := service.ListEntries("/"); err == nil {
		t.Fatal("ListEntries should require login")
	}
}

func TestRenameServiceListEntriesIncludesDirectories(t *testing.T) {
	client := &renameClient{}
	manager := session.NewManager(
		func(string) baidu.Client { return client },
		&session.MemoryStore{},
	)
	if _, err := manager.Activate("BDUSS=test"); err != nil {
		t.Fatal(err)
	}
	service := NewRenameService(manager)

	entries, err := service.ListEntries("/资料")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("ListEntries returned %d entries; want 3", len(entries))
	}
	if !entries[2].IsDir || entries[2].Name != "folder" {
		t.Fatalf("directory entry = %#v", entries[2])
	}
}

func TestRenameServiceListEntriesPage(t *testing.T) {
	client := &renameClient{}
	manager := session.NewManager(
		func(string) baidu.Client { return client },
		&session.MemoryStore{},
	)
	if _, err := manager.Activate("BDUSS=test"); err != nil {
		t.Fatal(err)
	}
	service := NewRenameService(manager)

	page, err := service.ListEntriesPage("/资料", 1, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Entries) != 1 || page.Page != 1 || !page.HasMore {
		t.Fatalf("page = %#v", page)
	}
}
