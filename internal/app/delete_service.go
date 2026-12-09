package app

import (
	"fmt"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/deleter"
	"github.com/anAI9527/baidupanTools/internal/session"
)

type DeletePreview struct {
	Directory          string         `json:"directory"`
	Recursive          bool           `json:"recursive"`
	IncludeDirectories bool           `json:"includeDirectories"`
	Rule               deleter.Rule   `json:"rule"`
	Items              []deleter.Item `json:"items"`
	MatchCount         int            `json:"matchCount"`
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

func (s *DeleteService) PreviewDelete(directory string, mode deleter.Mode, pattern string, recursive, includeDirectories bool) (DeletePreview, error) {
	files, err := s.filesForDelete(directory, recursive, includeDirectories)
	if err != nil {
		return DeletePreview{}, err
	}
	rule := deleter.Rule{Mode: mode, Pattern: pattern}
	items, err := deleter.BuildPreview(files, rule)
	if err != nil {
		return DeletePreview{}, err
	}
	if includeDirectories {
		items = deleter.CollapseDirectories(items)
	}
	return DeletePreview{
		Directory:          directory,
		Recursive:          recursive,
		IncludeDirectories: includeDirectories,
		Rule:               rule,
		Items:              items,
		MatchCount:         len(items),
	}, nil
}

func (s *DeleteService) ExecuteDelete(directory string, mode deleter.Mode, pattern string, recursive, includeDirectories bool, selectedPaths []string) (DeleteResult, error) {
	preview, err := s.PreviewDelete(directory, mode, pattern, recursive, includeDirectories)
	if err != nil {
		return DeleteResult{}, err
	}
	selected := make(map[string]bool, len(selectedPaths))
	for _, path := range selectedPaths {
		selected[path] = true
	}
	items := make([]deleter.Item, 0, len(selectedPaths))
	for _, item := range preview.Items {
		if selected[item.Path] {
			items = append(items, item)
		}
	}
	if len(items) == 0 {
		return DeleteResult{}, fmt.Errorf("没有勾选可删除的项目")
	}

	client, err := s.sessions.Current()
	if err != nil {
		return DeleteResult{}, err
	}
	result := DeleteResult{Items: items}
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

func (s *DeleteService) filesForDelete(directory string, recursive, includeDirectories bool) ([]deleter.File, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return nil, err
	}
	var entries []baidu.Entry
	if recursive {
		entries, err = client.ListRecursiveEntries(directory)
	} else {
		entries, err = client.ListEntries(directory)
	}
	if err != nil {
		return nil, err
	}

	files := make([]deleter.File, 0, len(entries))
	for _, entry := range entries {
		if includeDirectories || !entry.IsDir {
			files = append(files, deleter.File{Name: entry.Name, Path: entry.Path, IsDir: entry.IsDir})
		}
	}
	return files, nil
}
