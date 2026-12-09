package baidu

import (
	"io"
	"net/url"
	"strings"
	"testing"

	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs/pcserror"
)

type fakePCS struct {
	renamedFrom  string
	renamedTo    string
	pageNum      int
	page         int
	removed      []string
	moved        [][2]string
	mkdirPath    string
	recyclePage  int
	restoredIDs  []int64
	deletedIDs   []int64
	cleared      bool
	transferReq  map[string]string
	sharePage    int
	shareRecords baidupcs.ShareRecordInfoList
	canceledIDs  []int64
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

func (f *fakePCS) Search(string, string, bool) (baidupcs.FileDirectoryList, pcserror.Error) {
	return baidupcs.FileDirectoryList{
		{Path: "/资料/match.txt", Filename: "match.txt", FsID: 8},
	}, nil
}

func (f *fakePCS) FilesDirectoriesMeta(path string) (*baidupcs.FileDirectory, pcserror.Error) {
	if path == "/目标" {
		return &baidupcs.FileDirectory{Path: path, Filename: "目标", Isdir: true}, nil
	}
	errInfo := pcserror.NewPCSErrorInfo("meta")
	errInfo.SetRemoteError()
	return nil, errInfo
}

func (f *fakePCS) Mkdir(path string) pcserror.Error {
	f.mkdirPath = path
	return nil
}

func (f *fakePCS) Move(items ...*baidupcs.CpMvJSON) pcserror.Error {
	for _, item := range items {
		f.moved = append(f.moved, [2]string{item.From, item.To})
	}
	return nil
}

func (f *fakePCS) ShareSet(_ []string, option *baidupcs.ShareOption) (*baidupcs.Shared, pcserror.Error) {
	return &baidupcs.Shared{Link: "https://pan.baidu.com/s/test", Pwd: "abcd", ShareID: 9}, nil
}

func (f *fakePCS) ShareList(page int) (baidupcs.ShareRecordInfoList, pcserror.Error) {
	f.sharePage = page
	if f.shareRecords != nil {
		return f.shareRecords, nil
	}
	return baidupcs.ShareRecordInfoList{
		{
			ShareID:     51,
			Shortlink:   "1share",
			TypicalPath: "/资料/报告.pdf",
			Public:      1,
			ExpireType:  0,
			ExpireTime:  7200,
			ViewCount:   8,
		},
		{
			ShareID:     52,
			Shortlink:   "1expired",
			TypicalPath: "/资料/旧文件.pdf",
			ExpireType:  -1,
		},
	}, nil
}

func (f *fakePCS) ShareCancel(shareIDs []int64) pcserror.Error {
	f.canceledIDs = append(f.canceledIDs, shareIDs...)
	return nil
}

func (f *fakePCS) RecycleList(page int) (baidupcs.RecycleFDInfoList, pcserror.Error) {
	f.recyclePage = page
	return baidupcs.RecycleFDInfoList{
		{FsID: 31, Filename: "旧文件.txt", Path: "/旧文件.txt", Size: 128, Mtime: 1700000000, LeftTime: 20},
	}, nil
}

func (f *fakePCS) RecycleRestore(ids ...int64) ([]*baidupcs.FsIDJSON, pcserror.Error) {
	f.restoredIDs = append(f.restoredIDs, ids...)
	return []*baidupcs.FsIDJSON{{FsID: ids[0]}}, nil
}

func (f *fakePCS) RecycleDelete(ids ...int64) pcserror.Error {
	f.deletedIDs = append(f.deletedIDs, ids...)
	return nil
}

func (f *fakePCS) RecycleClear() (int, pcserror.Error) {
	f.cleared = true
	return 4, nil
}

func (f *fakePCS) AccessSharePage(string, bool) map[string]string {
	return map[string]string{
		"ErrMsg":   "0",
		"bdstoken": "token",
		"shareid":  "42",
		"share_uk": "99",
	}
}

func (f *fakePCS) GenerateShareQueryURL(subPath string, _ map[string]string) *url.URL {
	return &url.URL{Scheme: "https", Host: "pan.baidu.com", Path: "/share/" + subPath}
}

func (f *fakePCS) PostShareQuery(string, string, map[string]string) map[string]string {
	return map[string]string{"ErrMsg": "0"}
}

func (f *fakePCS) UpdatePCSCookies(bool) {}

func (f *fakePCS) ExtractShareInfo(string, string, string, string) map[string]string {
	return map[string]string{
		"ErrMsg":   "success",
		"filename": "资料",
		"fs_id":    "[1,2]",
		"item_num": "2",
	}
}

func (f *fakePCS) GenerateRequestQuery(_ string, data map[string]string) map[string]string {
	f.transferReq = make(map[string]string, len(data))
	for key, value := range data {
		f.transferReq[key] = value
	}
	return map[string]string{"ErrNo": "0", "filenames": "a.txt,b.txt"}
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

func TestPCSClientFileManagementOperations(t *testing.T) {
	fake := &fakePCS{}
	client := newWithAPI(fake)

	entries, err := client.SearchEntries("/资料", "match", true)
	if err != nil || len(entries) != 1 || entries[0].Name != "match.txt" {
		t.Fatalf("search = %#v, %v", entries, err)
	}
	created, err := client.EnsureDirectory("/新建")
	if err != nil || !created || fake.mkdirPath != "/新建" {
		t.Fatalf("ensure created=%v path=%q err=%v", created, fake.mkdirPath, err)
	}
	created, err = client.EnsureDirectory("/目标")
	if err != nil || created {
		t.Fatalf("existing dir created=%v err=%v", created, err)
	}
	if err := client.Move("/资料/a.txt", "/目标/a.txt"); err != nil {
		t.Fatal(err)
	}
	if len(fake.moved) != 1 || fake.moved[0][1] != "/目标/a.txt" {
		t.Fatalf("moved = %#v", fake.moved)
	}
	share, err := client.Share([]string{"/资料/a.txt"}, 0)
	if err != nil || share.Link == "" || share.Password != "abcd" {
		t.Fatalf("share = %#v, %v", share, err)
	}
}

func TestPCSClientShareManagement(t *testing.T) {
	fake := &fakePCS{}
	client := newWithAPI(fake)

	records, err := client.ListShares(2)
	if err != nil || fake.sharePage != 2 || len(records) != 2 {
		t.Fatalf("records = %#v, requested page = %d, err = %v", records, fake.sharePage, err)
	}
	if records[0].Link != "https://pan.baidu.com/s/1share" || records[0].Expired || !records[0].Public {
		t.Fatalf("first record = %#v", records[0])
	}
	if !records[1].Expired || records[1].Link != "https://pan.baidu.com/s/1expired" {
		t.Fatalf("second record = %#v", records[1])
	}

	canceled, err := client.CancelShares([]int64{51, 52})
	if err != nil || canceled != 2 || len(fake.canceledIDs) != 2 || fake.canceledIDs[1] != 52 {
		t.Fatalf("canceled = %d, IDs = %#v, err = %v", canceled, fake.canceledIDs, err)
	}
}

func TestPCSClientListSharesTreatsNegativeExpiryAsExpired(t *testing.T) {
	fake := &fakePCS{shareRecords: baidupcs.ShareRecordInfoList{{
		ShareID:     61,
		Shortlink:   "1negative",
		TypicalPath: "/资料/过期.pdf",
		ExpireTime:  -30,
	}}}
	client := newWithAPI(fake)

	records, err := client.ListShares(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || !records[0].Expired {
		t.Fatalf("records = %#v", records)
	}
}

func TestPCSClientRecycleOperations(t *testing.T) {
	fake := &fakePCS{}
	client := newWithAPI(fake)

	page, err := client.RecycleList(2)
	if err != nil || fake.recyclePage != 2 || len(page) != 1 || page[0].FsID != 31 {
		t.Fatalf("page = %#v, requested page = %d, err = %v", page, fake.recyclePage, err)
	}
	restored, err := client.RecycleRestore([]int64{31, 32})
	if err != nil || restored != 1 || len(fake.restoredIDs) != 2 {
		t.Fatalf("restored = %d, IDs = %#v, err = %v", restored, fake.restoredIDs, err)
	}
	deleted, err := client.RecycleDelete([]int64{41})
	if err != nil || deleted != 1 || len(fake.deletedIDs) != 1 {
		t.Fatalf("deleted = %d, IDs = %#v, err = %v", deleted, fake.deletedIDs, err)
	}
	cleared, err := client.RecycleClear()
	if err != nil || !fake.cleared || cleared != 4 {
		t.Fatalf("cleared = %d, called = %v, err = %v", cleared, fake.cleared, err)
	}
}

func TestPCSClientTransferShareCollectsMultipleFiles(t *testing.T) {
	fake := &fakePCS{}
	client := newWithAPI(fake)

	info, err := client.TransferShare(
		"通过网盘分享：https://pan.baidu.com/s/1test?pwd=a1b2",
		"",
		"/目标",
		true,
	)
	if err != nil {
		t.Fatal(err)
	}
	if info.Name != "资料等文件" || info.Path != "/目标/资料等文件" || !info.CollectionCreated {
		t.Fatalf("info = %#v", info)
	}
	if fake.transferReq["path"] != "/目标/资料等文件" || fake.transferReq["fs_id"] != "[1,2]" {
		t.Fatalf("transfer request = %#v", fake.transferReq)
	}
}

func TestPCSClientTransferShareRejectsInvalidLink(t *testing.T) {
	client := newWithAPI(&fakePCS{})

	if _, err := client.TransferShare("not-a-share-link", "a1b2", "/目标", false); err == nil {
		t.Fatal("expected invalid share link to fail")
	}
}
