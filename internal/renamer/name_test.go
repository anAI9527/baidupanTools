package renamer

import "testing"

func TestSplitName(t *testing.T) {
	tests := []struct {
		name string
		stem string
		ext  string
	}{
		{"报告.old.pdf", "报告.old", ".pdf"},
		{".gitignore", ".gitignore", ""},
		{"archive.tar.gz", "archive.tar", ".gz"},
		{"plain", "plain", ""},
	}

	for _, tt := range tests {
		stem, ext := SplitName(tt.name)
		if stem != tt.stem || ext != tt.ext {
			t.Errorf("SplitName(%q) = %q, %q; want %q, %q", tt.name, stem, ext, tt.stem, tt.ext)
		}
	}
}

func TestRuleApply(t *testing.T) {
	tests := []struct {
		name string
		rule Rule
		in   string
		want string
	}{
		{"literal stem", Rule{MatchLiteral, ScopeStem, "old", "new"}, "old.old.pdf", "new.new.pdf"},
		{"regex stem", Rule{MatchRegex, ScopeStem, `(\d+)`, `第$1集`}, "剧集01.mp4", "剧集第01集.mp4"},
		{"full name", Rule{MatchRegex, ScopeFull, `\.txt$`, ".md"}, "readme.txt", "readme.md"},
	}

	for _, tt := range tests {
		got, err := tt.rule.Apply(tt.in)
		if err != nil || got != tt.want {
			t.Errorf("%s: Apply(%q) = %q, %v; want %q", tt.name, tt.in, got, err, tt.want)
		}
	}
}
