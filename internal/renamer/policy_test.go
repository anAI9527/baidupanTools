package renamer

import "testing"

func TestResolveConflictPolicies(t *testing.T) {
	preview := Preview{Items: []Item{
		{SourceName: "a.txt", TargetName: "taken.txt", Status: StatusConflict},
		{SourceName: "b.txt", TargetName: "b-new.txt", Status: StatusReady},
	}}
	existing := []string{"a.txt", "b.txt", "taken.txt"}

	if _, err := Resolve(preview, existing, ConflictPolicyRejectAll); err == nil {
		t.Fatal("RejectAll should reject conflicts")
	}

	items, err := Resolve(preview, existing, ConflictPolicySkip)
	if err != nil || items[0].Status != StatusSkipped || items[1].Status != StatusReady {
		t.Fatalf("Skip result = %#v, %v", items, err)
	}

	items, err = Resolve(preview, existing, ConflictPolicyAutoSuffix)
	if err != nil || items[0].TargetName != "taken (1).txt" {
		t.Fatalf("AutoSuffix target = %q, %v", items[0].TargetName, err)
	}
}

func TestResolveAutoSuffixRejectsInvalidName(t *testing.T) {
	preview := Preview{InvalidCount: 1, Items: []Item{
		{SourceName: "a.txt", TargetName: "", Status: StatusInvalid},
	}}
	if _, err := Resolve(preview, []string{"a.txt"}, ConflictPolicyAutoSuffix); err == nil {
		t.Fatal("AutoSuffix should reject invalid names")
	}
}
