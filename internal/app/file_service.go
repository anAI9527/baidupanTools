package app

import (
	"fmt"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/session"
)

const (
	fileOpSuccess = "success"
	fileOpFailed  = "failed"
)

type FileOperationItem struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Status string `json:"status"`
	Reason string `json:"reason"`
}

type FileOperationResult struct {
	Items         []FileOperationItem `json:"items"`
	SuccessCount  int                 `json:"successCount"`
	FailedCount   int                 `json:"failedCount"`
	TargetCreated bool                `json:"targetCreated"`
}

type ShareResult struct {
	Link     string `json:"link"`
	Password string `json:"password"`
	ShareID  int64  `json:"shareId"`
}

type FileService struct {
	sessions *session.Manager
}

func NewFileService(manager *session.Manager) *FileService {
	return &FileService{sessions: manager}
}

func (s *FileService) ListEntriesPage(directory string, page, pageSize int) (EntryPage, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return EntryPage{}, err
	}
	result, err := client.ListEntriesPage(directory, page, pageSize)
	if err != nil {
		return EntryPage{}, err
	}
	return cloudEntryPage(result), nil
}

func (s *FileService) SearchFiles(directory, keyword string, recursive bool) ([]CloudEntry, error) {
	if strings.TrimSpace(keyword) == "" {
		return nil, fmt.Errorf("搜索关键词不能为空")
	}
	client, err := s.sessions.Current()
	if err != nil {
		return nil, err
	}
	entries, err := client.SearchEntries(directory, keyword, recursive)
	if err != nil {
		return nil, err
	}
	return cloudEntries(entries), nil
}

func (s *FileService) RenameEntry(source, newName string) error {
	newName = strings.TrimSpace(newName)
	if newName == "" || strings.ContainsAny(newName, `/\`) {
		return fmt.Errorf("新名称无效")
	}
	target := path.Join(path.Dir(source), newName)
	if target == source {
		return nil
	}
	client, err := s.sessions.Current()
	if err != nil {
		return err
	}
	return client.Rename(source, target)
}

func (s *FileService) DeleteSelected(paths []string) (FileOperationResult, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return FileOperationResult{}, err
	}
	return runFileOperations(paths, func(target string) error {
		return client.Remove(target)
	}), nil
}

func (s *FileService) MoveSelected(paths []string, targetDirectory string) (FileOperationResult, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return FileOperationResult{}, err
	}
	created, err := client.EnsureDirectory(targetDirectory)
	if err != nil {
		return FileOperationResult{}, err
	}
	result := runFileOperations(paths, func(source string) error {
		return client.Move(source, path.Join(targetDirectory, path.Base(source)))
	})
	result.TargetCreated = created
	return result, nil
}

func (s *FileService) ShareSelected(paths []string, period int) (ShareResult, error) {
	if len(paths) == 0 {
		return ShareResult{}, fmt.Errorf("请先选择文件或目录")
	}
	client, err := s.sessions.Current()
	if err != nil {
		return ShareResult{}, err
	}
	share, err := client.Share(paths, period)
	if err != nil {
		return ShareResult{}, err
	}
	return ShareResult{
		Link:     share.Link,
		Password: share.Password,
		ShareID:  share.ShareID,
	}, nil
}

func (s *FileService) ExportNames(directory string, fullPath, recursive bool, destination string) (int, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return 0, err
	}
	var entries []baidu.Entry
	if recursive {
		entries, err = client.ListRecursiveEntries(directory)
	} else {
		entries, err = client.ListEntries(directory)
	}
	if err != nil {
		return 0, err
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir {
			continue
		}
		if fullPath {
			names = append(names, entry.Path)
		} else {
			names = append(names, entry.Name)
		}
	}
	sort.Strings(names)
	data := strings.Join(names, "\n")
	if len(names) > 0 {
		data += "\n"
	}
	if err := os.WriteFile(destination, []byte(data), 0o644); err != nil {
		return 0, fmt.Errorf("导出文件名列表失败: %w", err)
	}
	return len(names), nil
}

func runFileOperations(paths []string, operation func(string) error) FileOperationResult {
	result := FileOperationResult{Items: make([]FileOperationItem, 0, len(paths))}
	for _, target := range paths {
		item := FileOperationItem{
			Name:   path.Base(target),
			Path:   target,
			Status: fileOpSuccess,
		}
		if err := operation(target); err != nil {
			item.Status = fileOpFailed
			item.Reason = err.Error()
			result.FailedCount++
		} else {
			result.SuccessCount++
		}
		result.Items = append(result.Items, item)
	}
	return result
}

func cloudEntries(entries []baidu.Entry) []CloudEntry {
	result := make([]CloudEntry, 0, len(entries))
	for _, entry := range entries {
		result = append(result, CloudEntry{
			Name:  entry.Name,
			Path:  entry.Path,
			IsDir: entry.IsDir,
			FsID:  entry.FsID,
		})
	}
	return result
}

func cloudEntryPage(result baidu.EntryPage) EntryPage {
	return EntryPage{
		Entries: cloudEntries(result.Entries),
		Page:    result.Page,
		HasMore: result.HasMore,
	}
}
