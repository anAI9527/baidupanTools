package app

import (
	"fmt"

	"github.com/anAI9527/baidupanTools/internal/session"
)

type RecycleItem struct {
	FsID       int64  `json:"fsId"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	IsDir      bool   `json:"isDir"`
	Size       int64  `json:"size"`
	ModifiedAt int64  `json:"modifiedAt"`
	LeftTime   int    `json:"leftTime"`
}

type RecyclePage struct {
	Entries []RecycleItem `json:"entries"`
	Page    int           `json:"page"`
}

type RecycleService struct {
	sessions *session.Manager
}

func NewRecycleService(manager *session.Manager) *RecycleService {
	return &RecycleService{sessions: manager}
}

func (s *RecycleService) ListRecycle(page int) (RecyclePage, error) {
	if page < 1 {
		page = 1
	}
	client, err := s.sessions.Current()
	if err != nil {
		return RecyclePage{}, err
	}
	entries, err := client.RecycleList(page)
	if err != nil {
		return RecyclePage{}, err
	}
	items := make([]RecycleItem, 0, len(entries))
	for _, entry := range entries {
		items = append(items, RecycleItem{
			FsID:       entry.FsID,
			Name:       entry.Name,
			Path:       entry.Path,
			IsDir:      entry.IsDir,
			Size:       entry.Size,
			ModifiedAt: entry.ModifiedAt,
			LeftTime:   entry.LeftTime,
		})
	}
	return RecyclePage{Entries: items, Page: page}, nil
}

func (s *RecycleService) RestoreRecycle(fsIDs []int64) (int, error) {
	ids, err := requireRecycleIDs(fsIDs)
	if err != nil {
		return 0, err
	}
	client, err := s.sessions.Current()
	if err != nil {
		return 0, err
	}
	return client.RecycleRestore(ids)
}

func (s *RecycleService) DeleteRecycle(fsIDs []int64) (int, error) {
	ids, err := requireRecycleIDs(fsIDs)
	if err != nil {
		return 0, err
	}
	client, err := s.sessions.Current()
	if err != nil {
		return 0, err
	}
	return client.RecycleDelete(ids)
}

func (s *RecycleService) ClearRecycle() (int, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return 0, err
	}
	return client.RecycleClear()
}

func requireRecycleIDs(fsIDs []int64) ([]int64, error) {
	ids := make([]int64, 0, len(fsIDs))
	for _, fsID := range fsIDs {
		if fsID > 0 {
			ids = append(ids, fsID)
		}
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("请先选择回收站项目")
	}
	return ids, nil
}
