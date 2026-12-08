package baidu

import (
	"testing"

	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs/pcserror"
)

type fakePCS struct {
	renamedFrom string
	renamedTo   string
}

func (f *fakePCS) QuotaInfo() (int64, int64, pcserror.Error) {
	return 100, 25, nil
}

func (f *fakePCS) Rename(from, to string) pcserror.Error {
	f.renamedFrom = from
	f.renamedTo = to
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
