# 百度网盘批量改名第一期实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 实现 Wails v3 桌面应用，通过 Cookie 登录百度网盘，对选定目录中的普通文件执行普通或正则批量改名。

**Architecture:** 第一期使用共享 `session.Manager`，对外注册独立的 `AccountService` 和 `RenameService`。纯 Go `renamer` 包负责规则和冲突计划，`baidu` 包封装 BaiduPCS-Go 的公开 `baidupcs` API；未来账号、文件、分享、离线下载和回收站功能按独立 Service 扩展。

**Tech Stack:** Go 1.26、Wails v3.0.0、Vue 3、TypeScript、Vite、BaiduPCS-Go v4.0.2、`zalando/go-keyring`

**Spec:** `docs/superpowers/specs/2026-12-08-baidupan-batch-rename-design.md`

## Global Constraints

- 模块路径必须为 `github.com/anAI9527/baidupanTools`。
- 远程仓库为 `git@github.com:anAI9527/baidupanTools.git`。
- Wails 使用 `v3.0.0`；BaiduPCS-Go 固定在 Git 子模块 `third_party/BaiduPCS-Go` 的 `v4.0.2`。
- 第一期只实现 `AccountService` 和 `RenameService`，不为未来功能创建空服务。
- 只处理当前目录普通文件，不递归，不修改目录。
- 默认仅处理文件名主体，可切换为完整文件名。
- 普通替换替换全部匹配；正则使用 Go `regexp`，支持 `$1`。
- 执行前必须重新读取目录并重新生成计划。
- Cookie 不得写入日志、普通配置文件或前端返回结构。
- 第一期不直接调用用户名密码登录；`baidupcs` 间接链接的 Baidu-Login 代码要求项目采用 GPL-3.0。

---

### Task 1: 初始化 Wails v3 骨架并接入远程主线

**Files:**
- Create: `main.go`
- Create: `wails.yaml`
- Create: `build/`
- Create: `frontend/`
- Modify: `go.mod`
- Reuse: 远程 `.gitignore`、`LICENSE`

**Interfaces:**
- Consumes: 已初始化的本地 Git 仓库和远程 `origin`。
- Produces: 可编译的 Wails Vue TypeScript 项目骨架。

- [ ] **Step 1: 安装 Wails CLI**

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
wails3 version
```

Expected: 输出 `v3.0.0`。Linux 需安装 `libgtk-4-dev`、`libwebkitgtk-6.0-dev`、`pkg-config` 和编译工具。

- [ ] **Step 2: 使用官方 Vue TypeScript 模板生成到临时目录**

```bash
wails3 init -n baidupanTools -d /tmp/baidupanTools-scaffold -t vue -mod github.com/anAI9527/baidupanTools
```

Expected: 临时目录包含 `main.go`、`wails.yaml`、`build/`、`frontend/`。

- [ ] **Step 3: 合并模板，不覆盖现有文档**

将模板的 `main.go`、`wails.yaml`、`build/`、`frontend/` 和 `gitignore` 合并到项目，重命名 `gitignore` 为 `.gitignore`。保留 `AGENTS.md`、`docs/` 和当前 `go.mod` 的模块名。

- [ ] **Step 4: 固定依赖**

```bash
go get github.com/wailsapp/wails/v3@v3.0.0
go get github.com/zalando/go-keyring@v0.2.6
git submodule add https://github.com/qjfoidnh/BaiduPCS-Go.git third_party/BaiduPCS-Go
git -C third_party/BaiduPCS-Go checkout v4.0.2
go mod edit -require=github.com/qjfoidnh/BaiduPCS-Go@v0.0.0
go mod edit -replace=github.com/qjfoidnh/BaiduPCS-Go=./third_party/BaiduPCS-Go
go mod tidy
```

Expected: `go.mod` 保持 `module github.com/anAI9527/baidupanTools`，三个依赖固定版本。

- [ ] **Step 5: 验证并提交**

```bash
go test ./...
cd frontend && npm install && npm run build
cd .. && git add .
git commit -m "chore: scaffold Wails v3 application"
```

Expected: Go 检查、前端构建成功，本地提交位于远程 `main` 初始提交之上。

---

### Task 2: 实现文件名拆分与替换规则

**Files:**
- Create: `internal/renamer/name.go`
- Test: `internal/renamer/name_test.go`

**Interfaces:**
- Produces:
  - `type MatchMode string`，常量 `MatchLiteral`、`MatchRegex`
  - `type Scope string`，常量 `ScopeStem`、`ScopeFull`
  - `type Rule struct { MatchMode MatchMode; Scope Scope; Pattern string; Replacement string }`
  - `func SplitName(name string) (stem, extension string)`
  - `func (r Rule) Apply(name string) (string, error)`

- [ ] **Step 1: 写失败测试**

```go
package renamer

import "testing"

func TestSplitName(t *testing.T) {
	tests := []struct{ name, stem, ext string }{
		{"报告.old.pdf", "报告.old", ".pdf"},
		{".gitignore", ".gitignore", ""},
		{"archive.tar.gz", "archive.tar", ".gz"},
	}
	for _, tt := range tests {
		stem, ext := SplitName(tt.name)
		if stem != tt.stem || ext != tt.ext {
			t.Fatalf("SplitName(%q) = %q,%q", tt.name, stem, ext)
		}
	}
}

func TestRuleApply(t *testing.T) {
	rule := Rule{MatchRegex, ScopeStem, `(\d+)`, `第$1集`}
	got, err := rule.Apply("剧集01.mp4")
	if err != nil || got != "剧集第01集.mp4" {
		t.Fatalf("Apply = %q, %v", got, err)
	}
}
```

- [ ] **Step 2: 运行测试并确认失败**

```bash
go test ./internal/renamer -v
```

Expected: FAIL，提示 `SplitName` 或 `Rule` 未定义。

- [ ] **Step 3: 实现规则**

```go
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

func SplitName(name string) (string, string) {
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
	if r.MatchMode == MatchLiteral {
		target = strings.ReplaceAll(target, r.Pattern, r.Replacement)
	} else {
		target = regexp.MustCompile(r.Pattern).ReplaceAllString(target, r.Replacement)
	}
	if r.Scope == ScopeStem {
		return target + extension, nil
	}
	return target, nil
}
```

- [ ] **Step 4: 运行测试并提交**

```bash
go test ./internal/renamer -v
git add internal/renamer
git commit -m "feat: add filename replacement rules"
```

Expected: PASS。

---

### Task 3: 生成预览并执行冲突策略

**Files:**
- Create: `internal/renamer/plan.go`
- Create: `internal/renamer/policy.go`
- Test: `internal/renamer/plan_test.go`
- Test: `internal/renamer/policy_test.go`

**Interfaces:**
- Consumes: Task 2 的 `Rule`、`SplitName`。
- Produces:
  - `type ItemStatus string`
  - `type Item struct { SourcePath, SourceName, TargetName, TargetPath string; Status ItemStatus; Reason string }`
  - `type Preview struct { Directory string; Items []Item; ReadyCount, UnchangedCount, ConflictCount, InvalidCount int }`
  - `type ConflictPolicy string`，常量 `ConflictPolicyRejectAll`、`ConflictPolicySkip`、`ConflictPolicyAutoSuffix`
  - `func BuildPreview(directory string, files, existing []string, rule Rule) (Preview, error)`
  - `func Resolve(preview Preview, existing []string, policy ConflictPolicy) ([]Item, error)`

- [ ] **Step 1: 写预览测试**

```go
package renamer

import "testing"

func TestBuildPreview(t *testing.T) {
	preview, err := BuildPreview(
		"/资料",
		[]string{"old-a.txt", "old-b.txt", "stay.txt"},
		[]string{"old-a.txt", "old-b.txt", "stay.txt", "taken-a.txt", "taken-b.txt"},
		Rule{MatchLiteral, ScopeStem, "old", "taken"},
	)
	if err != nil || preview.ConflictCount != 2 || preview.UnchangedCount != 1 {
		t.Fatalf("preview = %#v, %v", preview, err)
	}
}
```

- [ ] **Step 2: 实现预览**

```go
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
	occupied := map[string]bool{}
	for _, name := range existing {
		occupied[name] = true
	}
	sort.Strings(files)
	preview := Preview{Directory: directory}
	targets := map[string]int{}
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
		case validateName(target) != nil:
			item.Status = StatusInvalid
			item.Reason = validateName(target).Error()
		case occupied[target]:
			item.Status = StatusConflict
			item.Reason = "目标名称已存在"
		}
		targets[target]++
		preview.Items = append(preview.Items, item)
	}
	for index := range preview.Items {
		item := &preview.Items[index]
		if item.Status == StatusReady && targets[item.TargetName] > 1 {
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
```

- [ ] **Step 3: 写策略测试**

```go
package renamer

import "testing"

func TestResolvePolicies(t *testing.T) {
	preview := Preview{Items: []Item{
		{SourceName: "a.txt", TargetName: "taken.txt", Status: StatusConflict},
		{SourceName: "b.txt", TargetName: "b-new.txt", Status: StatusReady},
	}}
	if _, err := Resolve(preview, []string{"a.txt", "b.txt", "taken.txt"}, ConflictPolicyRejectAll); err == nil {
		t.Fatal("expected reject")
	}
	items, err := Resolve(preview, []string{"a.txt", "b.txt", "taken.txt"}, ConflictPolicySkip)
	if err != nil || items[0].Status != StatusSkipped {
		t.Fatalf("skip = %#v, %v", items, err)
	}
	items, err = Resolve(preview, []string{"a.txt", "b.txt", "taken.txt"}, ConflictPolicyAutoSuffix)
	if err != nil || items[0].TargetName != "taken (1).txt" {
		t.Fatalf("suffix = %#v, %v", items, err)
	}
}
```

- [ ] **Step 4: 实现策略**

```go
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
	occupied := map[string]bool{}
	for _, name := range existing {
		occupied[name] = true
	}
	switch policy {
	case ConflictPolicyRejectAll:
		if preview.ConflictCount > 0 || preview.InvalidCount > 0 {
			return nil, fmt.Errorf("存在冲突或非法名称")
		}
	case ConflictPolicySkip:
		for index := range items {
			if items[index].Status == StatusConflict || items[index].Status == StatusInvalid {
				items[index].Status = StatusSkipped
			}
		}
	case ConflictPolicyAutoSuffix:
		if preview.InvalidCount > 0 {
			return nil, fmt.Errorf("存在非法名称")
		}
		for index := range items {
			if items[index].Status == StatusConflict {
				name, err := availableName(items[index].TargetName, occupied)
				if err != nil {
					return nil, err
				}
				items[index].TargetName = name
				items[index].TargetPath = path.Join(preview.Directory, name)
				items[index].Status = StatusReady
			}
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
```

- [ ] **Step 5: 运行并提交**

```bash
go test ./internal/renamer -v
git add internal/renamer
git commit -m "feat: add rename preview and conflict policies"
```

Expected: PASS。

---

### Task 4: 封装 BaiduPCS-Go API

**Files:**
- Create: `internal/baidu/client.go`
- Test: `internal/baidu/client_test.go`

**Interfaces:**
- Produces:
  - `type Entry struct { Name, Path string; IsDir bool; FsID int64 }`
  - `type Client interface { Quota() (int64, int64, error); ListEntries(string) ([]Entry, error); Rename(string, string) error }`
  - `func NewPCSClient(cookie string) Client`

- [ ] **Step 1: 写失败测试**

```go
package baidu

import (
	"testing"

	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs/pcserror"
)

type fakePCS struct{ to string }

func (f *fakePCS) QuotaInfo() (int64, int64, pcserror.Error) { return 100, 25, nil }
func (f *fakePCS) Rename(_, to string) pcserror.Error        { f.to = to; return nil }
func (f *fakePCS) FilesDirectoriesList(string, *baidupcs.OrderOptions) (baidupcs.FileDirectoryList, pcserror.Error) {
	return baidupcs.FileDirectoryList{
		{Path: "/资料/a.txt", Filename: "a.txt", FsID: 1},
		{Path: "/资料/sub", Filename: "sub", FsID: 2, Isdir: true},
	}, nil
}

func TestListEntries(t *testing.T) {
	fake := &fakePCS{}
	client := newWithAPI(fake)
	entries, err := client.ListEntries("/资料")
	if err != nil || len(entries) != 2 || entries[0].FsID != 1 {
		t.Fatalf("entries = %#v, %v", entries, err)
	}
	if err := client.Rename("/资料/a.txt", "/资料/b.txt"); err != nil || fake.to != "/资料/b.txt" {
		t.Fatalf("rename = %q, %v", fake.to, err)
	}
}
```

- [ ] **Step 2: 实现适配层**

```go
package baidu

import (
	"fmt"
	"path"

	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs/pcserror"
)

const defaultAppID = 266719

type Entry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"isDir"`
	FsID  int64  `json:"fsId"`
}

type Client interface {
	Quota() (int64, int64, error)
	ListEntries(directory string) ([]Entry, error)
	Rename(from, to string) error
}

type pcsAPI interface {
	QuotaInfo() (int64, int64, pcserror.Error)
	FilesDirectoriesList(string, *baidupcs.OrderOptions) (baidupcs.FileDirectoryList, pcserror.Error)
	Rename(string, string) pcserror.Error
}

type pcsClient struct{ api pcsAPI }

func NewPCSClient(cookie string) Client {
	return newWithAPI(baidupcs.NewPCSWithCookieStr(defaultAppID, cookie))
}

func newWithAPI(api pcsAPI) Client { return &pcsClient{api: api} }

func (c *pcsClient) Quota() (int64, int64, error) {
	total, used, err := c.api.QuotaInfo()
	if err != nil {
		return 0, 0, fmt.Errorf("百度网盘登录验证失败: %w", err)
	}
	return total, used, nil
}

func (c *pcsClient) ListEntries(directory string) ([]Entry, error) {
	list, err := c.api.FilesDirectoriesList(path.Clean(directory), baidupcs.DefaultOrderOptions)
	if err != nil {
		return nil, fmt.Errorf("读取目录失败: %w", err)
	}
	entries := make([]Entry, 0, len(list))
	for _, item := range list {
		if item != nil {
			entries = append(entries, Entry{Name: item.Filename, Path: item.Path, IsDir: item.Isdir, FsID: item.FsID})
		}
	}
	return entries, nil
}

func (c *pcsClient) Rename(from, to string) error {
	if err := c.api.Rename(from, to); err != nil {
		return fmt.Errorf("改名失败: %w", err)
	}
	return nil
}
```

- [ ] **Step 3: 运行并提交**

```bash
go test ./internal/baidu -v
git add internal/baidu
git commit -m "feat: add BaiduPCS adapter"
```

Expected: PASS。

---

### Task 5: 实现共享会话和凭据存储

**Files:**
- Create: `internal/session/store.go`
- Create: `internal/session/manager.go`
- Test: `internal/session/manager_test.go`

**Interfaces:**
- Consumes: Task 4 的 `baidu.Client`。
- Produces:
  - `type Store interface { Load() (string, error); Save(string) error; Delete() error }`
  - `type MemoryStore struct{ Value string }`
  - `type LoginStatus struct { LoggedIn bool; Quota, Used int64; PersistenceWarning string }`
  - `type Manager`，方法 `Activate(cookie string, remember bool) (LoginStatus, error)`、`Restore() (LoginStatus, error)`、`Logout() error`、`Current() (baidu.Client, error)`。

- [ ] **Step 1: 写测试**

```go
package session

import (
	"testing"

	"github.com/anAI9527/baidupanTools/internal/baidu"
)

type fakeClient struct{}

func (fakeClient) Quota() (int64, int64, error)              { return 100, 10, nil }
func (fakeClient) ListEntries(string) ([]baidu.Entry, error) { return nil, nil }
func (fakeClient) Rename(string, string) error               { return nil }

func TestManager(t *testing.T) {
	store := &MemoryStore{}
	manager := NewManager(func(string) baidu.Client { return fakeClient{} }, store)
	status, err := manager.Activate("BDUSS=test", true)
	if err != nil || !status.LoggedIn {
		t.Fatalf("activate = %#v, %v", status, err)
	}
	if _, err := manager.Current(); err != nil {
		t.Fatal(err)
	}
	if err := manager.Logout(); err != nil || store.Value != "" {
		t.Fatalf("logout = %v, value=%q", err, store.Value)
	}
}
```

- [ ] **Step 2: 实现存储**

```go
package session

import (
	"errors"

	"github.com/zalando/go-keyring"
)

const (
	serviceName = "BaiduPanTools"
	accountName = "baidu-cookie"
)

type Store interface {
	Load() (string, error)
	Save(cookie string) error
	Delete() error
}

type keyringStore struct{}

func NewKeyringStore() Store { return keyringStore{} }
func (keyringStore) Load() (string, error) { return keyring.Get(serviceName, accountName) }
func (keyringStore) Save(cookie string) error { return keyring.Set(serviceName, accountName, cookie) }
func (keyringStore) Delete() error {
	err := keyring.Delete(serviceName, accountName)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

type MemoryStore struct{ Value string }

func (s *MemoryStore) Load() (string, error) {
	if s.Value == "" {
		return "", keyring.ErrNotFound
	}
	return s.Value, nil
}
func (s *MemoryStore) Save(cookie string) error { s.Value = cookie; return nil }
func (s *MemoryStore) Delete() error            { s.Value = ""; return nil }
```

- [ ] **Step 3: 实现 Manager**

```go
package session

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/zalando/go-keyring"
)

type LoginStatus struct {
	LoggedIn           bool   `json:"loggedIn"`
	Quota              int64  `json:"quota"`
	Used               int64  `json:"used"`
	PersistenceWarning string `json:"persistenceWarning"`
}

type Manager struct {
	mu      sync.RWMutex
	factory func(string) baidu.Client
	store   Store
	client  baidu.Client
}

func NewManager(factory func(string) baidu.Client, store Store) *Manager {
	return &Manager{factory: factory, store: store}
}

func (m *Manager) Activate(cookie string, remember bool) (LoginStatus, error) {
	cookie = strings.TrimSpace(cookie)
	if cookie == "" {
		return LoginStatus{}, errors.New("Cookie 不能为空")
	}
	client := m.factory(cookie)
	total, used, err := client.Quota()
	if err != nil {
		return LoginStatus{}, err
	}
	m.mu.Lock()
	m.client = client
	m.mu.Unlock()
	status := LoginStatus{LoggedIn: true, Quota: total, Used: used}
	if remember {
		if err := m.store.Save(cookie); err != nil {
			status.PersistenceWarning = fmt.Sprintf("Cookie 保存失败: %v", err)
		}
	} else if err := m.store.Delete(); err != nil {
		status.PersistenceWarning = fmt.Sprintf("旧 Cookie 清除失败: %v", err)
	}
	return status, nil
}

func (m *Manager) Restore() (LoginStatus, error) {
	cookie, err := m.store.Load()
	if errors.Is(err, keyring.ErrNotFound) {
		return LoginStatus{}, nil
	}
	if err != nil {
		return LoginStatus{}, err
	}
	client := m.factory(cookie)
	total, used, err := client.Quota()
	if err != nil {
		return LoginStatus{}, err
	}
	m.mu.Lock()
	m.client = client
	m.mu.Unlock()
	return LoginStatus{LoggedIn: true, Quota: total, Used: used}, nil
}

func (m *Manager) Logout() error {
	m.mu.Lock()
	m.client = nil
	m.mu.Unlock()
	return m.store.Delete()
}

func (m *Manager) Current() (baidu.Client, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.client == nil {
		return nil, errors.New("请先登录百度网盘")
	}
	return m.client, nil
}
```

- [ ] **Step 4: 运行并提交**

```bash
go test ./internal/session -v
git add internal/session
git commit -m "feat: add shared Baidu session manager"
```

Expected: PASS。

---

### Task 6: 实现 AccountService

**Files:**
- Create: `internal/app/account_service.go`
- Test: `internal/app/account_service_test.go`

**Interfaces:**
- Consumes: `session.Manager`。
- Produces:
  - `type AccountStatus struct { LoggedIn bool; Quota, Used int64; PersistenceWarning string }`
  - `func NewAccountService(manager *session.Manager) *AccountService`
  - `func (s *AccountService) Login(cookie string, remember bool) (AccountStatus, error)`
  - `func (s *AccountService) RestoreSession() (AccountStatus, error)`
  - `func (s *AccountService) Logout() error`

- [ ] **Step 1: 写测试**

```go
package app

import (
	"testing"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/session"
)

type quotaClient struct{}

func (quotaClient) Quota() (int64, int64, error)              { return 100, 10, nil }
func (quotaClient) ListEntries(string) ([]baidu.Entry, error) { return nil, nil }
func (quotaClient) Rename(string, string) error               { return nil }

func TestAccountService(t *testing.T) {
	store := &session.MemoryStore{}
	service := NewAccountService(session.NewManager(func(string) baidu.Client { return quotaClient{} }, store))
	status, err := service.Login("BDUSS=test", true)
	if err != nil || !status.LoggedIn || store.Value == "" {
		t.Fatalf("login = %#v, %v", status, err)
	}
	if err := service.Logout(); err != nil || store.Value != "" {
		t.Fatalf("logout = %v", err)
	}
}
```

- [ ] **Step 2: 实现服务**

```go
package app

import "github.com/anAI9527/baidupanTools/internal/session"

type AccountStatus struct {
	LoggedIn           bool  `json:"loggedIn"`
	Quota              int64 `json:"quota"`
	Used               int64 `json:"used"`
	PersistenceWarning string `json:"persistenceWarning"`
}

type AccountService struct{ sessions *session.Manager }

func NewAccountService(manager *session.Manager) *AccountService {
	return &AccountService{sessions: manager}
}

func (s *AccountService) Login(cookie string, remember bool) (AccountStatus, error) {
	status, err := s.sessions.Activate(cookie, remember)
	return AccountStatus(status), err
}

func (s *AccountService) RestoreSession() (AccountStatus, error) {
	status, err := s.sessions.Restore()
	return AccountStatus(status), err
}

func (s *AccountService) Logout() error { return s.sessions.Logout() }
```

- [ ] **Step 3: 运行并提交**

```bash
go test ./internal/app -run TestAccountService -v
git add internal/app/account_service.go internal/app/account_service_test.go
git commit -m "feat: add account service"
```

Expected: PASS。

---

### Task 7: 实现 RenameService

**Files:**
- Create: `internal/app/rename_service.go`
- Test: `internal/app/rename_service_test.go`

**Interfaces:**
- Consumes: `session.Manager`、`baidu.Client`、`renamer`。
- Produces:
  - `type CloudFile struct { Name, Path string }`
  - `type ExecutionResult struct { Items []renamer.Item; SuccessCount, FailedCount, SkippedCount int }`
  - `func NewRenameService(manager *session.Manager) *RenameService`
  - 方法 `ListFiles(string) ([]CloudFile, error)`、`PreviewRename(string, renamer.Rule) (renamer.Preview, error)`、`ExecuteRename(string, renamer.Rule, renamer.ConflictPolicy) (ExecutionResult, error)`。

- [ ] **Step 1: 写测试**

```go
package app

import (
	"testing"

	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/renamer"
	"github.com/anAI9527/baidupanTools/internal/session"
)

type renameClient struct{ renamed [][2]string }

func (c *renameClient) Quota() (int64, int64, error) { return 100, 10, nil }
func (c *renameClient) ListEntries(string) ([]baidu.Entry, error) {
	return []baidu.Entry{
		{Name: "old-a.txt", Path: "/资料/old-a.txt"},
		{Name: "old-b.txt", Path: "/资料/old-b.txt"},
		{Name: "folder", Path: "/资料/folder", IsDir: true},
	}, nil
}
func (c *renameClient) Rename(from, to string) error {
	c.renamed = append(c.renamed, [2]string{from, to})
	return nil
}

func TestRenameService(t *testing.T) {
	client := &renameClient{}
	manager := session.NewManager(func(string) baidu.Client { return client }, &session.MemoryStore{})
	if _, err := manager.Activate("BDUSS=test", false); err != nil {
		t.Fatal(err)
	}
	service := NewRenameService(manager)
	files, err := service.ListFiles("/资料")
	if err != nil || len(files) != 2 {
		t.Fatalf("files = %#v, %v", files, err)
	}
	rule := renamer.Rule{MatchMode: renamer.MatchLiteral, Scope: renamer.ScopeStem, Pattern: "old", Replacement: "new"}
	result, err := service.ExecuteRename("/资料", rule, renamer.ConflictPolicyRejectAll)
	if err != nil || result.SuccessCount != 2 || len(client.renamed) != 2 {
		t.Fatalf("result = %#v, %v", result, err)
	}
}
```

- [ ] **Step 2: 实现服务**

```go
package app

import (
	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/renamer"
	"github.com/anAI9527/baidupanTools/internal/session"
)

type CloudFile struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type ExecutionResult struct {
	Items        []renamer.Item `json:"items"`
	SuccessCount int            `json:"successCount"`
	FailedCount  int            `json:"failedCount"`
	SkippedCount int            `json:"skippedCount"`
}

type RenameService struct{ sessions *session.Manager }

func NewRenameService(manager *session.Manager) *RenameService {
	return &RenameService{sessions: manager}
}

func (s *RenameService) ListFiles(directory string) ([]CloudFile, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return nil, err
	}
	entries, err := client.ListEntries(directory)
	if err != nil {
		return nil, err
	}
	files := make([]CloudFile, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir {
			files = append(files, CloudFile{Name: entry.Name, Path: entry.Path})
		}
	}
	return files, nil
}

func (s *RenameService) PreviewRename(directory string, rule renamer.Rule) (renamer.Preview, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return renamer.Preview{}, err
	}
	entries, err := client.ListEntries(directory)
	if err != nil {
		return renamer.Preview{}, err
	}
	files, existing := splitEntries(entries)
	return renamer.BuildPreview(directory, files, existing, rule)
}

func (s *RenameService) ExecuteRename(directory string, rule renamer.Rule, policy renamer.ConflictPolicy) (ExecutionResult, error) {
	client, err := s.sessions.Current()
	if err != nil {
		return ExecutionResult{}, err
	}
	entries, err := client.ListEntries(directory)
	if err != nil {
		return ExecutionResult{}, err
	}
	files, existing := splitEntries(entries)
	preview, err := renamer.BuildPreview(directory, files, existing, rule)
	if err != nil {
		return ExecutionResult{}, err
	}
	items, err := renamer.Resolve(preview, existing, policy)
	if err != nil {
		return ExecutionResult{}, err
	}
	result := ExecutionResult{Items: items}
	for index := range result.Items {
		item := &result.Items[index]
		switch item.Status {
		case renamer.StatusReady:
			if err := client.Rename(item.SourcePath, item.TargetPath); err != nil {
				item.Status = renamer.StatusFailed
				item.Reason = err.Error()
				result.FailedCount++
			} else {
				item.Status = renamer.StatusSuccess
				result.SuccessCount++
			}
		case renamer.StatusSkipped:
			result.SkippedCount++
		}
	}
	return result, nil
}

func splitEntries(entries []baidu.Entry) (files, existing []string) {
	for _, entry := range entries {
		existing = append(existing, entry.Name)
		if !entry.IsDir {
			files = append(files, entry.Name)
		}
	}
	return files, existing
}
```

- [ ] **Step 3: 注册共享服务**

在 `main.go` 中创建共享 Manager，并注册两个服务：

```go
manager := session.NewManager(baidu.NewPCSClient, session.NewKeyringStore())
wailsApp := application.New(application.Options{
	Services: []application.Service{
		application.NewService(app.NewAccountService(manager)),
		application.NewService(app.NewRenameService(manager)),
	},
	Assets: application.AssetOptions{
		Handler: application.AssetFileServerFS(assets),
	},
})
```

- [ ] **Step 4: 生成绑定并测试**

```bash
wails3 generate bindings -clean -ts -i -d frontend/bindings
go test ./... -v
git add main.go internal/app frontend/bindings
git commit -m "feat: add rename service with shared session"
```

Expected: 生成 `accountservice`、`renameservice` 和 `renamer` 模型绑定，所有测试通过。

---

### Task 8: 实现登录、目录和改名界面

**Files:**
- Create: `frontend/src/App.vue`
- Create: `frontend/src/components/LoginView.vue`
- Create: `frontend/src/components/AppSidebar.vue`
- Create: `frontend/src/components/RenameWorkspace.vue`
- Modify: `frontend/public/style.css`

**Interfaces:**
- Consumes: 生成的 `AccountService`、`RenameService` 和 `renamer` 模型绑定。
- Produces: 独立登录页、左侧导航、右侧改名工作区，以及目录、规则、预览和结果界面。

- [ ] **Step 1: 实现状态与调用**

```ts
import { onMounted, ref } from "vue";
import * as AccountService from "../bindings/github.com/anAI9527/baidupanTools/internal/app/accountservice";
import * as RenameService from "../bindings/github.com/anAI9527/baidupanTools/internal/app/renameservice";
import {
  ConflictPolicy,
  MatchMode,
  Scope,
} from "../bindings/github.com/anAI9527/baidupanTools/internal/renamer/models";

const cookie = ref("");
const remember = ref(false);
const loggedIn = ref(false);
const directory = ref("/");
const files = ref<Awaited<ReturnType<typeof RenameService.ListFiles>>>([]);
const mode = ref(MatchMode.MatchLiteral);
const scope = ref(Scope.ScopeStem);
const pattern = ref("");
const replacement = ref("");
const preview = ref<Awaited<ReturnType<typeof RenameService.PreviewRename>> | null>(null);
const policy = ref(ConflictPolicy.ConflictPolicyRejectAll);
const result = ref<Awaited<ReturnType<typeof RenameService.ExecuteRename>> | null>(null);
const message = ref("");
const busy = ref(false);
```

- [ ] **Step 2: 实现动作**

```ts
function currentRule() {
  return {
    matchMode: mode.value,
    scope: scope.value,
    pattern: pattern.value,
    replacement: replacement.value,
  };
}

async function login() {
  const status = await AccountService.Login(cookie.value, remember.value);
  loggedIn.value = status.loggedIn;
  cookie.value = "";
  message.value = status.persistenceWarning || "登录成功";
  if (status.loggedIn) files.value = await RenameService.ListFiles(directory.value);
}

async function buildPreview() {
  preview.value = await RenameService.PreviewRename(directory.value, currentRule());
  result.value = null;
}

async function execute() {
  result.value = await RenameService.ExecuteRename(directory.value, currentRule(), policy.value);
  files.value = await RenameService.ListFiles(directory.value);
}

async function logout() {
  await AccountService.Logout();
  loggedIn.value = false;
  files.value = [];
  preview.value = null;
  result.value = null;
}

onMounted(async () => {
  const status = await AccountService.RestoreSession();
  loggedIn.value = status.loggedIn;
  if (status.loggedIn) files.value = await RenameService.ListFiles(directory.value);
});
```

- [ ] **Step 3: 实现模板**

页面结构必须包含：

- 未登录时只显示独立登录页，包含 Cookie 表单、记住登录和错误提示。
- 登录后左侧固定导航显示“批量改名”，并预留文件管理、分享转存、离线下载和回收站。
- 左栏底部显示账号状态、网盘容量和退出登录按钮。
- 右侧工作区包含目录输入、普通/正则替换、范围、查找和替换内容。
- 右侧工作区显示预览表、冲突策略、执行按钮、结果摘要和逐项结果。
- 窄屏时导航转为顶部横向导航，工作区单列显示。

- [ ] **Step 4: 构建并手工验证**

```bash
cd frontend && npm run build
cd .. && wails3 dev
```

Expected: 构建成功；手工流程能够登录、读取、预览、切换策略并执行。

- [ ] **Step 5: 提交**

```bash
git add frontend/src
git commit -m "feat: add account and rename interface"
```

---

### Task 9: 完成文档、许可证说明和 CI

**Files:**
- Create: `README.md`
- Create: `THIRD_PARTY_NOTICES.md`
- Create: `.github/workflows/build.yml`
- Modify: `AGENTS.md`

**Interfaces:**
- Consumes: 前八个任务完成的应用。
- Produces: 跨平台构建、发布说明和项目贡献文档。

- [ ] **Step 1: 写 README**

README 必须说明第一期功能、依赖安装、Wails 构建命令、Cookie 隐私、规则示例，以及后续账号和网盘功能路线。

- [ ] **Step 2: 添加第三方许可证**

```text
Wails v3 - MIT
BaiduPCS-Go (baidupcs) - Apache-2.0
Baidu-Login (bdcrypto) - GPL-3.0
zalando/go-keyring - MIT
```

- [ ] **Step 3: 更新 AGENTS.md**

替换“空项目”描述，加入真实目录结构、测试命令、Cookie 安全要求和“按领域扩展 Service”的架构约束。

- [ ] **Step 4: 添加三平台 CI**

CI 矩阵使用 `ubuntu-latest`、`macos-latest`、`windows-latest`，执行：

```bash
npm ci --prefix frontend
wails3 generate bindings -clean -ts -i -d frontend/bindings
go test ./...
wails3 build
```

Ubuntu 在构建前安装 `libgtk-4-dev`、`libwebkitgtk-6.0-dev` 和 `pkg-config`。

- [ ] **Step 5: 完整验证**

```bash
go test ./... -race
go vet ./...
cd frontend && npm run build
cd .. && wails3 build
git grep -n -E 'BDUSS=[^t]|STOKEN=[^t]|Cookie:' -- ':!docs'
git add README.md THIRD_PARTY_NOTICES.md AGENTS.md .github/workflows/build.yml
git commit -m "docs: add build and release guidance"
```

Expected: 检查无真实凭据，构建成功。

---

## 验收与交接

```bash
go test ./... -race
go vet ./...
cd frontend && npm run build
cd .. && wails3 build
```

真实测试目录需验证：

1. 普通替换 `old` 为 `new`。
2. 正则 `(\d+)` 替换为 `第$1集`。
3. 完整文件名模式修改扩展名。
4. 三种冲突策略的提示和执行结果。
5. 记住登录后的会话恢复。
6. 无效 Cookie、非法正则、无权限目录和单文件失败。
7. `AccountService.Logout` 后 `RenameService` 拒绝继续操作。
