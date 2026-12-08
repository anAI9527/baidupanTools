package baidu

import (
	"fmt"
	"path"

	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs/pcserror"
)

type panPageEntry struct {
	FsID           int64  `json:"fs_id"`
	Path           string `json:"path"`
	ServerFilename string `json:"server_filename"`
	Isdir          int8   `json:"isdir"`
}

type panPageData struct {
	*pcserror.PanErrorInfo
	List []panPageEntry `json:"list"`
}

func (c *pcsClient) ListEntriesPage(directory string, page, pageSize int) (EntryPage, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}
	if pageSize > 1000 {
		pageSize = 1000
	}

	reader, err := c.api.PrepareFilesDirectoriesList(
		path.Clean(directory),
		baidupcs.DefaultOrderOptions,
		pageSize,
		page,
	)
	if err != nil {
		return EntryPage{}, fmt.Errorf("读取目录失败: %w", err)
	}
	defer reader.Close()

	data := panPageData{
		PanErrorInfo: pcserror.NewPanErrorInfo(baidupcs.OperationFilesDirectoriesList),
	}
	if err := pcserror.HandleJSONParse(baidupcs.OperationFilesDirectoriesList, reader, &data); err != nil {
		return EntryPage{}, fmt.Errorf("读取目录失败: %w", err)
	}

	entries := make([]Entry, 0, len(data.List))
	for _, item := range data.List {
		entries = append(entries, Entry{
			Name:  item.ServerFilename,
			Path:  item.Path,
			IsDir: item.Isdir == 1,
			FsID:  item.FsID,
		})
	}
	return EntryPage{
		Entries: entries,
		Page:    page,
		HasMore: len(data.List) == pageSize,
	}, nil
}
