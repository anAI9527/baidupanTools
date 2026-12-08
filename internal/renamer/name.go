package renamer

import (
	"fmt"
	"regexp"
	"strings"
)

type MatchMode string

const (
	MatchLiteral MatchMode = "literal"
	MatchRegex   MatchMode = "regex"
)

type Scope string

const (
	ScopeStem Scope = "stem"
	ScopeFull Scope = "full"
)

type Rule struct {
	MatchMode   MatchMode `json:"matchMode"`
	Scope       Scope     `json:"scope"`
	Pattern     string    `json:"pattern"`
	Replacement string    `json:"replacement"`
}

var numericGroupReference = regexp.MustCompile(`\$(\d+)`)

func SplitName(name string) (stem, extension string) {
	index := strings.LastIndex(name, ".")
	if index <= 0 {
		return name, ""
	}
	return name[:index], name[index:]
}

func (r Rule) Validate() error {
	if r.MatchMode != MatchLiteral && r.MatchMode != MatchRegex {
		return fmt.Errorf("不支持的匹配模式")
	}
	if r.Scope != ScopeStem && r.Scope != ScopeFull {
		return fmt.Errorf("不支持的替换范围")
	}
	if r.Pattern == "" {
		return fmt.Errorf("查找内容不能为空")
	}
	if r.MatchMode == MatchRegex {
		if _, err := regexp.Compile(r.Pattern); err != nil {
			return fmt.Errorf("正则表达式无效: %w", err)
		}
	}
	return nil
}

func (r Rule) Apply(name string) (string, error) {
	if err := r.Validate(); err != nil {
		return "", err
	}

	target := name
	stem, extension := SplitName(name)
	if r.Scope == ScopeStem {
		target = stem
	}

	switch r.MatchMode {
	case MatchLiteral:
		target = strings.ReplaceAll(target, r.Pattern, r.Replacement)
	case MatchRegex:
		target = regexp.MustCompile(r.Pattern).ReplaceAllString(target, normalizeReplacement(r.Replacement))
	}

	if r.Scope == ScopeStem {
		target += extension
	}
	return target, nil
}

func normalizeReplacement(replacement string) string {
	return numericGroupReference.ReplaceAllStringFunc(replacement, func(match string) string {
		return "${" + match[1:] + "}"
	})
}
