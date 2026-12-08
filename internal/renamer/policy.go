package renamer

import (
	"fmt"
	"path"
)

type ConflictPolicy string

const (
	ConflictPolicyRejectAll  ConflictPolicy = "reject_all"
	ConflictPolicySkip       ConflictPolicy = "skip_conflicts"
	ConflictPolicyAutoSuffix ConflictPolicy = "auto_suffix"
)

func Resolve(preview Preview, existing []string, policy ConflictPolicy) ([]Item, error) {
	items := append([]Item(nil), preview.Items...)
	occupied := make(map[string]bool, len(existing)+len(items))
	for _, name := range existing {
		occupied[name] = true
	}
	conflictCount, invalidCount := 0, 0
	for _, item := range items {
		switch item.Status {
		case StatusConflict:
			conflictCount++
		case StatusInvalid:
			invalidCount++
		}
	}

	switch policy {
	case ConflictPolicyRejectAll:
		if conflictCount > 0 || invalidCount > 0 {
			return nil, fmt.Errorf("存在 %d 个冲突和 %d 个非法名称，无法执行", conflictCount, invalidCount)
		}
	case ConflictPolicySkip:
		for index := range items {
			if items[index].Status == StatusConflict || items[index].Status == StatusInvalid {
				items[index].Status = StatusSkipped
			}
		}
	case ConflictPolicyAutoSuffix:
		if invalidCount > 0 {
			return nil, fmt.Errorf("存在 %d 个非法名称，无法执行", invalidCount)
		}
		for _, item := range items {
			if item.Status == StatusReady {
				occupied[item.TargetName] = true
			}
		}
		for index := range items {
			if items[index].Status != StatusConflict {
				continue
			}
			target, err := availableName(items[index].TargetName, occupied)
			if err != nil {
				return nil, err
			}
			items[index].TargetName = target
			items[index].TargetPath = path.Join(preview.Directory, target)
			items[index].Status = StatusReady
			items[index].Reason = "已自动调整冲突名称"
		}
	default:
		return nil, fmt.Errorf("未知冲突策略")
	}

	return items, nil
}

func availableName(target string, occupied map[string]bool) (string, error) {
	stem, extension := SplitName(target)
	for index := 1; index <= 999; index++ {
		candidate := fmt.Sprintf("%s (%d)%s", stem, index, extension)
		if !occupied[candidate] {
			occupied[candidate] = true
			return candidate, nil
		}
	}
	return "", fmt.Errorf("自动生成文件名超过 999 次")
}
