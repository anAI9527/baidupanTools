package app

import (
	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/renamer"
	"github.com/anAI9527/baidupanTools/internal/session"
)

type CloudEntry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"isDir"`
	FsID  int64  `json:"fsId"`
}

type EntryPage struct {
	Entries []CloudEntry `json:"entries"`
	Page    int          `json:"page"`
	HasMore bool         `json:"hasMore"`
}

type ExecutionResult struct {
	Items        []renamer.Item `json:"items"`
	SuccessCount int            `json:"successCount"`
	FailedCount  int            `json:"failedCount"`
	SkippedCount int            `json:"skippedCount"`
}

type RenameService struct {
	sessions *session.Manager
}

func NewRenameService(manager *session.Manager) *RenameService {
	return &RenameService{sessions: manager}
}

func (s *RenameService) ListEntries(directory string) ([]CloudEntry, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return nil, err
	}
	entries, err := client.ListEntries(directory)
	if err != nil {
		return nil, err
	}

	result := make([]CloudEntry, 0, len(entries))
	for _, entry := range entries {
		result = append(result, CloudEntry{
			Name:  entry.Name,
			Path:  entry.Path,
			IsDir: entry.IsDir,
			FsID:  entry.FsID,
		})
	}
	return result, nil
}

func (s *RenameService) ListEntriesPage(directory string, page, pageSize int) (EntryPage, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return EntryPage{}, err
	}
	result, err := client.ListEntriesPage(directory, page, pageSize)
	if err != nil {
		return EntryPage{}, err
	}

	entries := make([]CloudEntry, 0, len(result.Entries))
	for _, entry := range result.Entries {
		entries = append(entries, CloudEntry{
			Name:  entry.Name,
			Path:  entry.Path,
			IsDir: entry.IsDir,
			FsID:  entry.FsID,
		})
	}
	return EntryPage{Entries: entries, Page: result.Page, HasMore: result.HasMore}, nil
}

func (s *RenameService) PreviewRename(directory string, rule renamer.Rule) (renamer.Preview, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return renamer.Preview{}, err
	}
	entries, err := client.ListEntries(directory)
	if err != nil {
		return renamer.Preview{}, err
	}

	files, existing := splitEntries(entries)
	return renamer.BuildPreview(directory, files, existing, rule)
}

func (s *RenameService) ExecuteRename(directory string, rule renamer.Rule, policy renamer.ConflictPolicy) (ExecutionResult, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return ExecutionResult{}, err
	}
	entries, err := client.ListEntries(directory)
	if err != nil {
		return ExecutionResult{}, err
	}

	files, existing := splitEntries(entries)
	preview, err := renamer.BuildPreview(directory, files, existing, rule)
	if err != nil {
		return ExecutionResult{}, err
	}
	items, err := renamer.Resolve(preview, existing, policy)
	if err != nil {
		return ExecutionResult{}, err
	}

	result := ExecutionResult{Items: items}
	for index := range result.Items {
		item := &result.Items[index]
		switch item.Status {
		case renamer.StatusReady:
			if err := client.Rename(item.SourcePath, item.TargetPath); err != nil {
				item.Status = renamer.StatusFailed
				item.Reason = err.Error()
				result.FailedCount++
			} else {
				item.Status = renamer.StatusSuccess
				result.SuccessCount++
			}
		case renamer.StatusSkipped:
			result.SkippedCount++
		}
	}
	return result, nil
}

func splitEntries(entries []baidu.Entry) (files, existing []string) {
	for _, entry := range entries {
		existing = append(existing, entry.Name)
		if !entry.IsDir {
			files = append(files, entry.Name)
		}
	}
	return files, existing
}
