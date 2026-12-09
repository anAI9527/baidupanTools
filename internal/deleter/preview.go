package deleter

import (
	"sort"
	"strings"
)

type ItemStatus string

const (
	StatusReady   ItemStatus = "ready"
	StatusDeleted ItemStatus = "deleted"
	StatusFailed  ItemStatus = "failed"
)

type File struct {
	Name  string
	Path  string
	IsDir bool
}

type Item struct {
	Name   string     `json:"name"`
	Path   string     `json:"path"`
	IsDir  bool       `json:"isDir"`
	Status ItemStatus `json:"status"`
	Reason string     `json:"reason"`
}

func BuildPreview(files []File, rule Rule) ([]Item, error) {
	items := make([]Item, 0, len(files))
	for _, file := range files {
		matched, err := rule.Matches(file.Name)
		if err != nil {
			return nil, err
		}
		if matched {
			items = append(items, Item{
				Name:   file.Name,
				Path:   file.Path,
				IsDir:  file.IsDir,
				Status: StatusReady,
			})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Path < items[j].Path })
	return items, nil
}

func CollapseDirectories(items []Item) []Item {
	sort.Slice(items, func(i, j int) bool { return items[i].Path < items[j].Path })
	result := make([]Item, 0, len(items))
	directories := make([]string, 0)
	for _, item := range items {
		skip := false
		for _, directory := range directories {
			if strings.HasPrefix(item.Path, strings.TrimSuffix(directory, "/")+"/") {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		result = append(result, item)
		if item.IsDir {
			directories = append(directories, item.Path)
		}
	}
	return result
}
