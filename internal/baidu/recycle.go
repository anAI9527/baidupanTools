package baidu

import "fmt"

func (c *pcsClient) RecycleList(page int) ([]RecycleEntry, error) {
	if page < 1 {
		page = 1
	}
	list, err := c.api.RecycleList(page)
	if err != nil {
		return nil, fmt.Errorf("读取回收站失败: %w", err)
	}
	entries := make([]RecycleEntry, 0, len(list))
	for _, item := range list {
		if item == nil {
			continue
		}
		entries = append(entries, RecycleEntry{
			FsID:       item.FsID,
			Name:       item.Filename,
			Path:       item.Path,
			IsDir:      item.Isdir == 1,
			Size:       item.Size,
			ModifiedAt: item.Mtime,
			LeftTime:   item.LeftTime,
		})
	}
	return entries, nil
}

func (c *pcsClient) RecycleRestore(fsIDs []int64) (int, error) {
	restored, err := c.api.RecycleRestore(fsIDs...)
	if err != nil {
		return len(restored), fmt.Errorf("还原回收站项目失败: %w", err)
	}
	return len(restored), nil
}

func (c *pcsClient) RecycleDelete(fsIDs []int64) (int, error) {
	if err := c.api.RecycleDelete(fsIDs...); err != nil {
		return 0, fmt.Errorf("删除回收站项目失败: %w", err)
	}
	return len(fsIDs), nil
}

func (c *pcsClient) RecycleClear() (int, error) {
	count, err := c.api.RecycleClear()
	if err != nil {
		return count, fmt.Errorf("清空回收站失败: %w", err)
	}
	return count, nil
}
