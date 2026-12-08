package deleter

import (
	"fmt"
	"regexp"
	"strings"
)

type Mode string

const (
	ModeSuffix Mode = "suffix"
	ModeRegex  Mode = "regex"
)

type Rule struct {
	Mode    Mode   `json:"mode"`
	Pattern string `json:"pattern"`
}

func (r Rule) Validate() error {
	if strings.TrimSpace(r.Pattern) == "" {
		return fmt.Errorf("匹配内容不能为空")
	}
	switch r.Mode {
	case ModeSuffix:
		return nil
	case ModeRegex:
		if _, err := regexp.Compile(r.Pattern); err != nil {
			return fmt.Errorf("正则表达式无效: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("不支持的匹配方式")
	}
}

func (r Rule) Matches(name string) (bool, error) {
	if err := r.Validate(); err != nil {
		return false, err
	}
	if r.Mode == ModeRegex {
		return regexp.MustCompile(r.Pattern).MatchString(name), nil
	}

	suffix := strings.ToLower(strings.TrimSpace(r.Pattern))
	if !strings.HasPrefix(suffix, ".") {
		suffix = "." + suffix
	}
	return strings.HasSuffix(strings.ToLower(name), suffix), nil
}
