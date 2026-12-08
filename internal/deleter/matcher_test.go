package deleter

import "testing"

func TestSuffixMatch(t *testing.T) {
	rule := Rule{Mode: ModeSuffix, Pattern: "TMP"}
	for _, name := range []string{"old.tmp", "UPPER.TMP"} {
		matched, err := rule.Matches(name)
		if err != nil || !matched {
			t.Fatalf("Matches(%q) = %v, %v", name, matched, err)
		}
	}
	if matched, err := rule.Matches("keep.txt"); err != nil || matched {
		t.Fatalf("Matches(keep.txt) = %v, %v", matched, err)
	}
}

func TestRegexMatch(t *testing.T) {
	rule := Rule{Mode: ModeRegex, Pattern: `\.(tmp|log)$`}
	if matched, err := rule.Matches("cleanup.LOG"); err != nil || matched {
		t.Fatalf("regex should be case-sensitive by default: %v, %v", matched, err)
	}
	rule.Pattern = `(?i)\.(tmp|log)$`
	if matched, err := rule.Matches("cleanup.LOG"); err != nil || !matched {
		t.Fatalf("case-insensitive regex = %v, %v", matched, err)
	}
}

func TestRuleValidation(t *testing.T) {
	if err := (Rule{Mode: ModeSuffix, Pattern: ""}).Validate(); err == nil {
		t.Fatal("empty suffix should be invalid")
	}
	if err := (Rule{Mode: ModeRegex, Pattern: "["}).Validate(); err == nil {
		t.Fatal("invalid regex should be rejected")
	}
}
