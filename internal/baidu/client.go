package baidu

import (
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"

	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs/pcserror"
)

const defaultAppID = 266719

type Entry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"isDir"`
	FsID  int64  `json:"fsId"`
}

type Profile struct {
	UID     int64
	BDUSS   string
	STOKEN  string
	Cookies string
}

type EntryPage struct {
	Entries []Entry
	Page    int
	HasMore bool
}

type ShareInfo struct {
	Link     string `json:"link"`
	Password string `json:"password"`
	ShareID  int64  `json:"shareId"`
}

type ShareRecord struct {
	ShareID    int64  `json:"shareId"`
	Link       string `json:"link"`
	Shortlink  string `json:"shortlink"`
	Path       string `json:"path"`
	Public     bool   `json:"public"`
	Expired    bool   `json:"expired"`
	ExpireTime int64  `json:"expireTime"`
	ViewCount  int    `json:"viewCount"`
}

type RecycleEntry struct {
	FsID       int64  `json:"fsId"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	IsDir      bool   `json:"isDir"`
	Size       int64  `json:"size"`
	ModifiedAt int64  `json:"modifiedAt"`
	LeftTime   int    `json:"leftTime"`
}

type TransferInfo struct {
	Name              string `json:"name"`
	Path              string `json:"path"`
	TargetCreated     bool   `json:"targetCreated"`
	CollectionCreated bool   `json:"collectionCreated"`
}

type Client interface {
	Quota() (total, used int64, err error)
	Profile() (Profile, error)
	ListEntries(directory string) ([]Entry, error)
	ListEntriesPage(directory string, page, pageSize int) (EntryPage, error)
	ListRecursiveEntries(directory string) ([]Entry, error)
	SearchEntries(directory, keyword string, recursive bool) ([]Entry, error)
	EnsureDirectory(directory string) (created bool, err error)
	Rename(from, to string) error
	Remove(path string) error
	Move(from, to string) error
	Share(paths []string, period int) (ShareInfo, error)
	ListShares(page int) ([]ShareRecord, error)
	CancelShares(shareIDs []int64) (int, error)
	TransferShare(link, password, targetDirectory string, collect bool) (TransferInfo, error)
	RecycleList(page int) ([]RecycleEntry, error)
	RecycleRestore(fsIDs []int64) (int, error)
	RecycleDelete(fsIDs []int64) (int, error)
	RecycleClear() (int, error)
}

type pcsAPI interface {
	QuotaInfo() (int64, int64, pcserror.Error)
	UK() (int64, pcserror.Error)
	GetBDUSS() string
	FilesDirectoriesList(string, *baidupcs.OrderOptions) (baidupcs.FileDirectoryList, pcserror.Error)
	FilesDirectoriesRecurseList(string, *baidupcs.OrderOptions, baidupcs.HandleFileDirectoryFunc) baidupcs.FileDirectoryList
	FilesDirectoriesMeta(string) (*baidupcs.FileDirectory, pcserror.Error)
	PrepareFilesDirectoriesList(string, *baidupcs.OrderOptions, int, int) (io.ReadCloser, pcserror.Error)
	Search(string, string, bool) (baidupcs.FileDirectoryList, pcserror.Error)
	Mkdir(string) pcserror.Error
	Rename(string, string) pcserror.Error
	Remove(...string) pcserror.Error
	Move(...*baidupcs.CpMvJSON) pcserror.Error
	ShareSet([]string, *baidupcs.ShareOption) (*baidupcs.Shared, pcserror.Error)
	ShareList(int) (baidupcs.ShareRecordInfoList, pcserror.Error)
	ShareCancel([]int64) pcserror.Error
	RecycleList(int) (baidupcs.RecycleFDInfoList, pcserror.Error)
	RecycleRestore(...int64) ([]*baidupcs.FsIDJSON, pcserror.Error)
	RecycleDelete(...int64) pcserror.Error
	RecycleClear() (int, pcserror.Error)
	AccessSharePage(string, bool) map[string]string
	GenerateShareQueryURL(string, map[string]string) *url.URL
	PostShareQuery(string, string, map[string]string) map[string]string
	UpdatePCSCookies(bool)
	ExtractShareInfo(string, string, string, string) map[string]string
	GenerateRequestQuery(string, map[string]string) map[string]string
}

type pcsClient struct {
	api    pcsAPI
	cookie string
}

func NewPCSClient(cookie string) Client {
	return newWithAPI(baidupcs.NewPCSWithCookieStr(defaultAppID, cookie), cookie)
}

func newWithAPI(api pcsAPI, cookies ...string) Client {
	cookie := ""
	if len(cookies) > 0 {
		cookie = cookies[0]
	}
	return &pcsClient{api: api, cookie: cookie}
}

func (c *pcsClient) Quota() (int64, int64, error) {
	total, used, err := c.api.QuotaInfo()
	if err != nil {
		return 0, 0, fmt.Errorf("百度网盘登录验证失败: %w", err)
	}
	return total, used, nil
}

func (c *pcsClient) ListEntries(directory string) ([]Entry, error) {
	list, err := c.api.FilesDirectoriesList(path.Clean(directory), baidupcs.DefaultOrderOptions)
	if err != nil {
		return nil, fmt.Errorf("读取目录失败: %w", err)
	}

	entries := make([]Entry, 0, len(list))
	for _, item := range list {
		if item == nil {
			continue
		}
		entries = append(entries, Entry{
			Name:  item.Filename,
			Path:  item.Path,
			IsDir: item.Isdir,
			FsID:  item.FsID,
		})
	}
	return entries, nil
}

func (c *pcsClient) Profile() (Profile, error) {
	uid, err := c.api.UK()
	if err != nil {
		return Profile{}, fmt.Errorf("获取账号信息失败: %w", err)
	}
	bduss := c.api.GetBDUSS()
	if bduss == "" {
		bduss = cookieValue(c.cookie, "BDUSS")
	}
	return Profile{
		UID:     uid,
		BDUSS:   bduss,
		STOKEN:  cookieValue(c.cookie, "STOKEN"),
		Cookies: c.cookie,
	}, nil
}

func (c *pcsClient) ListRecursiveEntries(directory string) ([]Entry, error) {
	var callbackErr pcserror.Error
	entries := make([]Entry, 0)
	c.api.FilesDirectoriesRecurseList(
		path.Clean(directory),
		baidupcs.DefaultOrderOptions,
		func(_ int, _ string, item *baidupcs.FileDirectory, err pcserror.Error) bool {
			if err != nil {
				callbackErr = err
				return false
			}
			if item != nil {
				entries = append(entries, Entry{
					Name:  item.Filename,
					Path:  item.Path,
					IsDir: item.Isdir,
					FsID:  item.FsID,
				})
			}
			return true
		},
	)
	if callbackErr != nil {
		return nil, fmt.Errorf("递归读取目录失败: %w", callbackErr)
	}
	return entries, nil
}

func (c *pcsClient) SearchEntries(directory, keyword string, recursive bool) ([]Entry, error) {
	list, err := c.api.Search(path.Clean(directory), keyword, recursive)
	if err != nil {
		return nil, fmt.Errorf("搜索文件失败: %w", err)
	}
	entries := make([]Entry, 0, len(list))
	for _, item := range list {
		if item != nil {
			entries = append(entries, Entry{
				Name:  item.Filename,
				Path:  item.Path,
				IsDir: item.Isdir,
				FsID:  item.FsID,
			})
		}
	}
	return entries, nil
}

func (c *pcsClient) EnsureDirectory(directory string) (bool, error) {
	directory = path.Clean(directory)
	meta, err := c.api.FilesDirectoriesMeta(directory)
	if err == nil {
		if meta == nil || !meta.Isdir {
			return false, fmt.Errorf("目标路径不是目录: %s", directory)
		}
		return false, nil
	}
	if err.GetErrType() != pcserror.ErrTypeRemoteError {
		return false, fmt.Errorf("检查目标目录失败: %w", err)
	}
	if mkdirErr := c.api.Mkdir(directory); mkdirErr != nil {
		return false, fmt.Errorf("创建目标目录失败: %w", mkdirErr)
	}
	return true, nil
}

func (c *pcsClient) Rename(from, to string) error {
	if err := c.api.Rename(from, to); err != nil {
		return fmt.Errorf("改名失败: %w", err)
	}
	return nil
}

func (c *pcsClient) Remove(target string) error {
	if err := c.api.Remove(target); err != nil {
		return fmt.Errorf("删除失败: %w", err)
	}
	return nil
}

func (c *pcsClient) Move(from, to string) error {
	if err := c.api.Move(&baidupcs.CpMvJSON{From: from, To: to}); err != nil {
		return fmt.Errorf("移动失败: %w", err)
	}
	return nil
}

func (c *pcsClient) Share(paths []string, period int) (ShareInfo, error) {
	shared, err := c.api.ShareSet(paths, &baidupcs.ShareOption{Period: period})
	if err != nil {
		return ShareInfo{}, fmt.Errorf("创建分享失败: %w", err)
	}
	return ShareInfo{
		Link:     shared.Link,
		Password: shared.Pwd,
		ShareID:  shared.ShareID,
	}, nil
}

func cookieValue(cookies, name string) string {
	for _, part := range strings.Split(cookies, ";") {
		key, value, found := strings.Cut(strings.TrimSpace(part), "=")
		if found && key == name {
			return value
		}
	}
	return ""
}
