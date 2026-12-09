package deleter

import "testing"

func TestBuildPreviewIncludesDirectories(t *testing.T) {
	items, err := BuildPreview([]File{
		{Name: "a.tmp", Path: "/root/a.tmp"},
		{Name: "cache.tmp", Path: "/root/cache.tmp", IsDir: true},
	}, Rule{Mode: ModeSuffix, Pattern: ".tmp"})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || !items[1].IsDir {
		t.Fatalf("items = %#v", items)
	}
}

func TestCollapseDirectoriesSkipsSelectedDescendants(t *testing.T) {
	items := []Item{
		{Name: "a.tmp", Path: "/root/a.tmp"},
		{Name: "cache.tmp", Path: "/root/cache.tmp", IsDir: true},
		{Name: "nested.tmp", Path: "/root/cache.tmp/nested.tmp"},
	}
	collapsed := CollapseDirectories(items)
	if len(collapsed) != 2 || collapsed[1].Name != "cache.tmp" {
		t.Fatalf("collapsed = %#v", collapsed)
	}
}
