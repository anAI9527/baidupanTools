package baidu

import (
	"fmt"
	"io"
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

type Client interface {
	Quota() (total, used int64, err error)
	Profile() (Profile, error)
	ListEntries(directory string) ([]Entry, error)
	ListEntriesPage(directory string, page, pageSize int) (EntryPage, error)
	ListRecursiveEntries(directory string) ([]Entry, error)
	Rename(from, to string) error
	Remove(path string) error
}

type pcsAPI interface {
	QuotaInfo() (int64, int64, pcserror.Error)
	UK() (int64, pcserror.Error)
	GetBDUSS() string
	FilesDirectoriesList(string, *baidupcs.OrderOptions) (baidupcs.FileDirectoryList, pcserror.Error)
	FilesDirectoriesRecurseList(string, *baidupcs.OrderOptions, baidupcs.HandleFileDirectoryFunc) baidupcs.FileDirectoryList
	PrepareFilesDirectoriesList(string, *baidupcs.OrderOptions, int, int) (io.ReadCloser, pcserror.Error)
	Rename(string, string) pcserror.Error
	Remove(...string) pcserror.Error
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

func cookieValue(cookies, name string) string {
	for _, part := range strings.Split(cookies, ";") {
		key, value, found := strings.Cut(strings.TrimSpace(part), "=")
		if found && key == name {
			return value
		}
	}
	return ""
}
