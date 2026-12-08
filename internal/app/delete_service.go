package app

import (
	"fmt"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/deleter"
	"github.com/anAI9527/baidupanTools/internal/session"
)

type DeletePreview struct {
	Directory  string         `json:"directory"`
	Recursive  bool           `json:"recursive"`
	Rule       deleter.Rule   `json:"rule"`
	Items      []deleter.Item `json:"items"`
	MatchCount int            `json:"matchCount"`
}

type DeleteResult struct {
	Items        []deleter.Item `json:"items"`
	SuccessCount int            `json:"successCount"`
	FailedCount  int            `json:"failedCount"`
}

type DeleteService struct {
	sessions *session.Manager
}

func NewDeleteService(manager *session.Manager) *DeleteService {
	return &DeleteService{sessions: manager}
}

func (s *DeleteService) PreviewDelete(directory string, mode deleter.Mode, pattern string, recursive bool) (DeletePreview, error) {
	files, err := s.filesForDelete(directory, recursive)
	if err != nil {
		return DeletePreview{}, err
	}
	rule := deleter.Rule{Mode: mode, Pattern: pattern}
	items, err := deleter.BuildPreview(files, rule)
	if err != nil {
		return DeletePreview{}, err
	}
	return DeletePreview{
		Directory:  directory,
		Recursive:  recursive,
		Rule:       rule,
		Items:      items,
		MatchCount: len(items),
	}, nil
}

func (s *DeleteService) ExecuteDelete(directory string, mode deleter.Mode, pattern string, recursive bool) (DeleteResult, error) {
	preview, err := s.PreviewDelete(directory, mode, pattern, recursive)
	if err != nil {
		return DeleteResult{}, err
	}
	if len(preview.Items) == 0 {
		return DeleteResult{}, fmt.Errorf("没有匹配的文件")
	}

	client, err := s.sessions.Current()
	if err != nil {
		return DeleteResult{}, err
	}
	result := DeleteResult{Items: preview.Items}
	for index := range result.Items {
		item := &result.Items[index]
		if err := client.Remove(item.Path); err != nil {
			item.Status = deleter.StatusFailed
			item.Reason = err.Error()
			result.FailedCount++
			continue
		}
		item.Status = deleter.StatusDeleted
		result.SuccessCount++
	}
	return result, nil
}

func (s *DeleteService) filesForDelete(directory string, recursive bool) ([]deleter.File, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return nil, err
	}
	var entries []baidu.Entry
	if recursive {
		entries, err = client.ListRecursiveFiles(directory)
	} else {
		entries, err = client.ListEntries(directory)
	}
	if err != nil {
		return nil, err
	}

	files := make([]deleter.File, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir {
			files = append(files, deleter.File{Name: entry.Name, Path: entry.Path})
		}
	}
	return files, nil
}
