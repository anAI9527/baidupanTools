package renamer

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

type ItemStatus string

const (
	StatusReady     ItemStatus = "ready"
	StatusUnchanged ItemStatus = "unchanged"
	StatusConflict  ItemStatus = "conflict"
	StatusInvalid   ItemStatus = "invalid"
	StatusSkipped   ItemStatus = "skipped"
	StatusSuccess   ItemStatus = "success"
	StatusFailed    ItemStatus = "failed"
)

type Item struct {
	SourcePath string     `json:"sourcePath"`
	SourceName string     `json:"sourceName"`
	TargetName string     `json:"targetName"`
	TargetPath string     `json:"targetPath"`
	Status     ItemStatus `json:"status"`
	Reason     string     `json:"reason"`
}

type Preview struct {
	Directory      string `json:"directory"`
	Items          []Item `json:"items"`
	ReadyCount     int    `json:"readyCount"`
	UnchangedCount int    `json:"unchangedCount"`
	ConflictCount  int    `json:"conflictCount"`
	InvalidCount   int    `json:"invalidCount"`
}

func BuildPreview(directory string, files, existing []string, rule Rule) (Preview, error) {
	directory = path.Clean(directory)
	occupied := make(map[string]bool, len(existing))
	for _, name := range existing {
		occupied[name] = true
	}

	sort.Strings(files)
	preview := Preview{Directory: directory, Items: make([]Item, 0, len(files))}
	targetCounts := make(map[string]int, len(files))

	for _, name := range files {
		target, err := rule.Apply(name)
		if err != nil {
			return Preview{}, err
		}

		item := Item{
			SourcePath: path.Join(directory, name),
			SourceName: name,
			TargetName: target,
			TargetPath: path.Join(directory, target),
			Status:     StatusReady,
		}

		switch {
		case target == name:
			item.Status = StatusUnchanged
		default:
			if err := validateName(target); err != nil {
				item.Status = StatusInvalid
				item.Reason = err.Error()
			} else if occupied[target] {
				item.Status = StatusConflict
				item.Reason = "目标名称已存在"
			}
		}

		targetCounts[target]++
		preview.Items = append(preview.Items, item)
	}

	for index := range preview.Items {
		item := &preview.Items[index]
		if item.Status == StatusReady && targetCounts[item.TargetName] > 1 {
			item.Status = StatusConflict
			item.Reason = "多个文件会得到相同名称"
		}
		switch item.Status {
		case StatusReady:
			preview.ReadyCount++
		case StatusUnchanged:
			preview.UnchangedCount++
		case StatusConflict:
			preview.ConflictCount++
		case StatusInvalid:
			preview.InvalidCount++
		}
	}

	return preview, nil
}

func validateName(name string) error {
	if name == "" || name == "." || name == ".." {
		return fmt.Errorf("目标名称为空或无效")
	}
	if strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("目标名称不能包含路径分隔符")
	}
	for _, r := range name {
		if r < 32 || r == 127 {
			return fmt.Errorf("目标名称包含控制字符")
		}
	}
	return nil
}
