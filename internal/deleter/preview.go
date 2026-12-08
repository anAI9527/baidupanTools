package deleter

import "sort"

type ItemStatus string

const (
	StatusReady   ItemStatus = "ready"
	StatusDeleted ItemStatus = "deleted"
	StatusFailed  ItemStatus = "failed"
)

type File struct {
	Name string
	Path string
}

type Item struct {
	Name   string     `json:"name"`
	Path   string     `json:"path"`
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
				Status: StatusReady,
			})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Path < items[j].Path })
	return items, nil
}
