package baidu

import (
	"fmt"
	"strings"
)

func (c *pcsClient) ListShares(page int) ([]ShareRecord, error) {
	if page < 1 {
		page = 1
	}
	records, err := c.api.ShareList(page)
	if err != nil {
		return nil, fmt.Errorf("读取分享列表失败: %w", err)
	}
	result := make([]ShareRecord, 0, len(records))
	for _, record := range records {
		if record == nil {
			continue
		}
		link := record.Shortlink
		if link != "" && !strings.HasPrefix(link, "http://") && !strings.HasPrefix(link, "https://") {
			link = "https://pan.baidu.com/s/" + link
		}
		result = append(result, ShareRecord{
			ShareID:    record.ShareID,
			Link:       link,
			Shortlink:  record.Shortlink,
			Path:       record.TypicalPath,
			Public:     record.Public != 0,
			Expired:    record.ExpireType == -1 || record.ExpireTime < 0,
			ExpireTime: record.ExpireTime,
			ViewCount:  record.ViewCount,
		})
	}
	return result, nil
}

func (c *pcsClient) CancelShares(shareIDs []int64) (int, error) {
	if err := c.api.ShareCancel(shareIDs); err != nil {
		return 0, fmt.Errorf("取消分享失败: %w", err)
	}
	return len(shareIDs), nil
}
