package baidu

import (
	"fmt"
	"path"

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

type Client interface {
	Quota() (total, used int64, err error)
	ListEntries(directory string) ([]Entry, error)
	Rename(from, to string) error
}

type pcsAPI interface {
	QuotaInfo() (int64, int64, pcserror.Error)
	FilesDirectoriesList(string, *baidupcs.OrderOptions) (baidupcs.FileDirectoryList, pcserror.Error)
	Rename(string, string) pcserror.Error
}

type pcsClient struct {
	api pcsAPI
}

func NewPCSClient(cookie string) Client {
	return newWithAPI(baidupcs.NewPCSWithCookieStr(defaultAppID, cookie))
}

func newWithAPI(api pcsAPI) Client {
	return &pcsClient{api: api}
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

func (c *pcsClient) Rename(from, to string) error {
	if err := c.api.Rename(from, to); err != nil {
		return fmt.Errorf("改名失败: %w", err)
	}
	return nil
}
