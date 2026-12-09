package app

import (
	"fmt"

	"github.com/anAI9527/baidupanTools/internal/session"
)

type ShareItem struct {
	ShareID    int64  `json:"shareId"`
	Link       string `json:"link"`
	Shortlink  string `json:"shortlink"`
	Path       string `json:"path"`
	Public     bool   `json:"public"`
	Expired    bool   `json:"expired"`
	ExpireTime int64  `json:"expireTime"`
	ViewCount  int    `json:"viewCount"`
}

type SharePage struct {
	Items []ShareItem `json:"items"`
	Page  int         `json:"page"`
}

type ShareService struct {
	sessions *session.Manager
}

func NewShareService(manager *session.Manager) *ShareService {
	return &ShareService{sessions: manager}
}

func (s *ShareService) ListShares(page int) (SharePage, error) {
	if page < 1 {
		page = 1
	}
	client, err := s.sessions.Current()
	if err != nil {
		return SharePage{}, err
	}
	records, err := client.ListShares(page)
	if err != nil {
		return SharePage{}, err
	}
	items := make([]ShareItem, 0, len(records))
	for _, record := range records {
		items = append(items, ShareItem{
			ShareID:    record.ShareID,
			Link:       record.Link,
			Shortlink:  record.Shortlink,
			Path:       record.Path,
			Public:     record.Public,
			Expired:    record.Expired,
			ExpireTime: record.ExpireTime,
			ViewCount:  record.ViewCount,
		})
	}
	return SharePage{Items: items, Page: page}, nil
}

func (s *ShareService) CancelShares(shareIDs []int64) (int, error) {
	ids := make([]int64, 0, len(shareIDs))
	for _, shareID := range shareIDs {
		if shareID > 0 {
			ids = append(ids, shareID)
		}
	}
	if len(ids) == 0 {
		return 0, fmt.Errorf("请先选择要取消的分享")
	}
	client, err := s.sessions.Current()
	if err != nil {
		return 0, err
	}
	return client.CancelShares(ids)
}

func (s *ShareService) FindExpiredShares() ([]int64, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return nil, err
	}

	seen := make(map[int64]struct{})
	expired := make([]int64, 0)
	for page := 1; ; page++ {
		records, err := client.ListShares(page)
		if err != nil {
			return nil, err
		}
		if len(records) == 0 {
			break
		}

		newRecords := 0
		for _, record := range records {
			if record.ShareID <= 0 {
				continue
			}
			if _, exists := seen[record.ShareID]; exists {
				continue
			}
			seen[record.ShareID] = struct{}{}
			newRecords++
			if record.Expired || record.ExpireTime < 0 {
				expired = append(expired, record.ShareID)
			}
		}
		if newRecords == 0 {
			break
		}
	}
	return expired, nil
}
