package renamer

import "testing"

func TestBuildPreview(t *testing.T) {
	preview, err := BuildPreview(
		"/资料",
		[]string{"old-a.txt", "old-b.txt", "stay.txt"},
		[]string{"old-a.txt", "old-b.txt", "stay.txt", "taken-a.txt", "taken-b.txt"},
		Rule{MatchLiteral, ScopeStem, "old", "taken"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if preview.ConflictCount != 2 || preview.UnchangedCount != 1 {
		t.Fatalf("counts = ready:%d unchanged:%d conflict:%d", preview.ReadyCount, preview.UnchangedCount, preview.ConflictCount)
	}
}

func TestBuildPreviewRejectsDuplicateTargets(t *testing.T) {
	preview, err := BuildPreview(
		"/",
		[]string{"a1.txt", "a2.txt"},
		[]string{"a1.txt", "a2.txt"},
		Rule{MatchRegex, ScopeStem, `a\d`, "a"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if preview.ConflictCount != 2 {
		t.Fatalf("ConflictCount = %d; want 2", preview.ConflictCount)
	}
}
