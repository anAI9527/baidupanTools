package baidu

import (
	"io"
	"strings"
	"testing"

	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs/pcserror"
)

type fakePCS struct {
	renamedFrom string
	renamedTo   string
	pageNum     int
	page        int
	removed     []string
}

func (f *fakePCS) QuotaInfo() (int64, int64, pcserror.Error) {
	return 100, 25, nil
}

func (f *fakePCS) Rename(from, to string) pcserror.Error {
	f.renamedFrom = from
	f.renamedTo = to
	return nil
}

func (f *fakePCS) UK() (int64, pcserror.Error) { return 123, nil }
func (f *fakePCS) GetBDUSS() string            { return "bduss-value" }

func (f *fakePCS) PrepareFilesDirectoriesList(_ string, _ *baidupcs.OrderOptions, num, page int) (io.ReadCloser, pcserror.Error) {
	f.pageNum = num
	f.page = page
	if page > 1 {
		return io.NopCloser(strings.NewReader(`{"errno":0,"list":[]}`)), nil
	}
	return io.NopCloser(strings.NewReader(`{"errno":0,"list":[
		{"fs_id":1,"path":"/资料/a.txt","server_filename":"a.txt","isdir":0},
		{"fs_id":2,"path":"/资料/sub","server_filename":"sub","isdir":1}
	]}`)), nil
}

func (f *fakePCS) FilesDirectoriesRecurseList(_ string, _ *baidupcs.OrderOptions, handle baidupcs.HandleFileDirectoryFunc) baidupcs.FileDirectoryList {
	handle(0, "/资料/a.txt", &baidupcs.FileDirectory{Path: "/资料/a.txt", Filename: "a.txt", FsID: 1}, nil)
	handle(0, "/资料/sub", &baidupcs.FileDirectory{Path: "/资料/sub", Filename: "sub", FsID: 2, Isdir: true}, nil)
	return nil
}

func (f *fakePCS) Remove(paths ...string) pcserror.Error {
	f.removed = append(f.removed, paths...)
	return nil
}

func (f *fakePCS) FilesDirectoriesList(string, *baidupcs.OrderOptions) (baidupcs.FileDirectoryList, pcserror.Error) {
	return baidupcs.FileDirectoryList{
		{Path: "/资料/a.txt", Filename: "a.txt", FsID: 1},
		{Path: "/资料/sub", Filename: "sub", FsID: 2, Isdir: true},
	}, nil
}

func TestPCSClientListEntries(t *testing.T) {
	client := newWithAPI(&fakePCS{})
	entries, err := client.ListEntries("/资料")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].FsID != 1 || !entries[1].IsDir {
		t.Fatalf("entries = %#v", entries)
	}
}

func TestPCSClientRename(t *testing.T) {
	fake := &fakePCS{}
	client := newWithAPI(fake)

	if err := client.Rename("/资料/a.txt", "/资料/b.txt"); err != nil {
		t.Fatal(err)
	}
	if fake.renamedFrom != "/资料/a.txt" || fake.renamedTo != "/资料/b.txt" {
		t.Fatalf("rename = %q -> %q", fake.renamedFrom, fake.renamedTo)
	}
}

func TestPCSClientProfile(t *testing.T) {
	client := newWithAPI(&fakePCS{}, "BDUSS=bduss-value; STOKEN=stoken-value")
	profile, err := client.Profile()
	if err != nil {
		t.Fatal(err)
	}
	if profile.UID != 123 || profile.BDUSS != "bduss-value" || profile.STOKEN != "stoken-value" {
		t.Fatalf("profile = %#v", profile)
	}
}

func TestPCSClientListEntriesPage(t *testing.T) {
	fake := &fakePCS{}
	client := newWithAPI(fake, "BDUSS=test")
	page, err := client.ListEntriesPage("/资料", 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Entries) != 2 || !page.HasMore {
		t.Fatalf("page = %#v", page)
	}
	if fake.pageNum != 2 || fake.page != 1 {
		t.Fatalf("pagination = num:%d page:%d", fake.pageNum, fake.page)
	}
}

func TestPCSClientListRecursiveEntries(t *testing.T) {
	client := newWithAPI(&fakePCS{})
	entries, err := client.ListRecursiveEntries("/资料")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Name != "a.txt" || entries[0].IsDir || !entries[1].IsDir {
		t.Fatalf("entries = %#v", entries)
	}
}

func TestPCSClientRemove(t *testing.T) {
	fake := &fakePCS{}
	client := newWithAPI(fake)
	if err := client.Remove("/资料/a.txt"); err != nil {
		t.Fatal(err)
	}
	if len(fake.removed) != 1 || fake.removed[0] != "/资料/a.txt" {
		t.Fatalf("removed = %#v", fake.removed)
	}
}
