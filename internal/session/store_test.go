package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestFileStorePersistsWithPrivatePermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.json")
	store := NewFileStore(path)

	if _, err := store.Load(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Load empty = %v; want ErrNotFound", err)
	}
	if err := store.Save("BDUSS=test; STOKEN=test"); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permissions = %o; want 600", info.Mode().Perm())
	}
	cookie, err := store.Load()
	if err != nil || cookie != "BDUSS=test; STOKEN=test" {
		t.Fatalf("Load = %q, %v", cookie, err)
	}
	if err := store.Delete(); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Load after delete = %v; want ErrNotFound", err)
	}
}

func TestBaiduPCSConfigStoreImportsActiveUser(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pcs_config.json")
	data := `{
  "baidu_active_uid": 2,
  "baidu_user_list": [
    {"uid": 1, "name": "first", "bduss": "one", "stoken": "one"},
    {"uid": 2, "name": "active", "cookies": "BDUSS=active; STOKEN=active-token"}
  ]
}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}

	cookie, err := NewBaiduPCSConfigStore(path).Load()
	if err != nil {
		t.Fatal(err)
	}
	if cookie != "BDUSS=active; STOKEN=active-token" {
		t.Fatalf("cookie = %q", cookie)
	}
}

func TestBaiduPCSConfigStoreBuildsCookieFromTokens(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pcs_config.json")
	data := `{
  "baidu_active_uid": 7,
  "baidu_user_list": [{"uid": 7, "bduss": "bduss-value", "stoken": "stoken-value"}]
}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}

	cookie, err := NewBaiduPCSConfigStore(path).Load()
	if err != nil || cookie != "BDUSS=bduss-value; STOKEN=stoken-value" {
		t.Fatalf("cookie = %q, %v", cookie, err)
	}
}

type unavailableStore struct{}

func (unavailableStore) Load() (string, error) { return "", ErrNotFound }
func (unavailableStore) Save(string) error     { return errors.New("unavailable") }
func (unavailableStore) Delete() error         { return nil }

func TestChainStoreFallsBackForLoadAndSave(t *testing.T) {
	fallback := &MemoryStore{}
	store := NewChainStore(
		[]Store{unavailableStore{}, fallback},
		[]Store{unavailableStore{}, fallback},
	)

	if err := store.Save("BDUSS=fallback"); err != nil {
		t.Fatal(err)
	}
	if fallback.Value != "BDUSS=fallback" {
		t.Fatalf("fallback value = %q", fallback.Value)
	}
	cookie, err := store.Load()
	if err != nil || cookie != "BDUSS=fallback" {
		t.Fatalf("Load = %q, %v", cookie, err)
	}
}

func TestBaiduPCSConfigPathHonorsEnvironment(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("BAIDUPCS_GO_CONFIG_DIR", dir)
	path, err := BaiduPCSConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(dir, "pcs_config.json") {
		t.Fatalf("path = %q", path)
	}
}

func TestBaiduPCSConfigPathUsesDotConfigOnUnix(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows uses APPDATA")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("BAIDUPCS_GO_CONFIG_DIR", "")

	path, err := BaiduPCSConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".config", "BaiduPCS-Go", "pcs_config.json")
	if path != want {
		t.Fatalf("path = %q; want %q", path, want)
	}
}

func TestDefaultBaiduPCSConfigPathPlatforms(t *testing.T) {
	tests := []struct {
		name    string
		goos    string
		appData string
		home    string
		want    string
	}{
		{
			name:    "windows",
			goos:    "windows",
			appData: `C:\Users\alice\AppData\Roaming`,
			want:    "C:/Users/alice/AppData/Roaming/BaiduPCS-Go/pcs_config.json",
		},
		{
			name: "linux",
			goos: "linux",
			home: "/home/alice",
			want: "/home/alice/.config/BaiduPCS-Go/pcs_config.json",
		},
		{
			name: "darwin",
			goos: "darwin",
			home: "/Users/alice",
			want: "/Users/alice/.config/BaiduPCS-Go/pcs_config.json",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path, err := defaultBaiduPCSConfigPath(tt.goos, tt.appData, tt.home)
			if err != nil {
				t.Fatal(err)
			}
			if filepath.ToSlash(path) != tt.want {
				t.Fatalf("path = %q; want %q", path, tt.want)
			}
		})
	}
}

func TestDefaultBaiduPCSConfigPathRequiresPlatformDirectory(t *testing.T) {
	if _, err := defaultBaiduPCSConfigPath("windows", "", `C:\Users\alice`); err == nil {
		t.Fatal("Windows path should require APPDATA")
	}
	if _, err := defaultBaiduPCSConfigPath("linux", "", ""); err == nil {
		t.Fatal("Linux path should require HOME")
	}
}

func TestBaiduPCSConfigStoreUpsertCreatesCompatibleConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pcs_config.json")
	store := NewBaiduPCSConfigStore(path)
	credential := AccountCredential{
		UID:     42,
		Name:    "alice",
		BDUSS:   "bduss-value",
		STOKEN:  "stoken-value",
		Cookies: "BDUSS=bduss-value; STOKEN=stoken-value",
	}
	if err := store.Upsert(credential); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permissions = %o; want 600", info.Mode().Perm())
	}
	accounts, err := store.ListAccounts()
	if err != nil || len(accounts) != 1 {
		t.Fatalf("accounts = %#v, %v", accounts, err)
	}
	if !accounts[0].Active || accounts[0].UID != 42 || accounts[0].Name != "alice" {
		t.Fatalf("account = %#v", accounts[0])
	}
	cookie, err := store.Load()
	if err != nil || cookie != credential.Cookies {
		t.Fatalf("Load = %q, %v", cookie, err)
	}
}

func TestBaiduPCSConfigStoreUpsertPreservesExistingData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pcs_config.json")
	data := `{
  "baidu_active_uid": 1,
  "custom_field": {"keep": true},
  "baidu_user_list": [{"uid": 1, "name": "existing", "bduss": "old", "cookies": "BDUSS=old"}]
}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewBaiduPCSConfigStore(path)
	if err := store.Upsert(AccountCredential{
		UID:     2,
		Name:    "second",
		BDUSS:   "new",
		STOKEN:  "new-token",
		Cookies: "BDUSS=new; STOKEN=new-token",
	}); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var config map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&config); err != nil {
		t.Fatal(err)
	}
	if config["custom_field"] == nil {
		t.Fatal("custom field was not preserved")
	}
	accounts, err := store.ListAccounts()
	if err != nil || len(accounts) != 2 {
		t.Fatalf("accounts = %#v, %v", accounts, err)
	}
	if accounts[1].UID != 2 || !accounts[1].Active {
		t.Fatalf("active account = %#v", accounts[1])
	}
}

func TestBaiduPCSConfigStoreSetActive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pcs_config.json")
	data := `{
  "baidu_active_uid": 1,
  "baidu_user_list": [
    {"uid": 1, "name": "one", "cookies": "BDUSS=one"},
    {"uid": 2, "name": "two", "cookies": "BDUSS=two"}
  ]
}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewBaiduPCSConfigStore(path)
	if err := store.SetActive(2); err != nil {
		t.Fatal(err)
	}
	cookie, err := store.Load()
	if err != nil || cookie != "BDUSS=two" {
		t.Fatalf("Load = %q, %v", cookie, err)
	}
}

func TestBaiduPCSConfigStoreDeleteActiveAccount(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pcs_config.json")
	data := `{
  "baidu_active_uid": 1,
  "baidu_user_list": [
    {"uid": 1, "name": "one", "cookies": "BDUSS=one"},
    {"uid": 2, "name": "two", "cookies": "BDUSS=two"}
  ]
}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewBaiduPCSConfigStore(path)
	nextUID, deletedActive, err := store.DeleteAccount(1)
	if err != nil {
		t.Fatal(err)
	}
	if !deletedActive || nextUID != 2 {
		t.Fatalf("nextUID = %d, deletedActive = %v", nextUID, deletedActive)
	}
	accounts, err := store.ListAccounts()
	if err != nil || len(accounts) != 1 || accounts[0].UID != 2 || !accounts[0].Active {
		t.Fatalf("accounts = %#v, %v", accounts, err)
	}
}

func TestBaiduPCSConfigStoreDeleteInactiveAccount(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pcs_config.json")
	data := `{
  "baidu_active_uid": 1,
  "baidu_user_list": [
    {"uid": 1, "name": "one", "cookies": "BDUSS=one"},
    {"uid": 2, "name": "two", "cookies": "BDUSS=two"}
  ]
}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewBaiduPCSConfigStore(path)
	nextUID, deletedActive, err := store.DeleteAccount(2)
	if err != nil {
		t.Fatal(err)
	}
	if deletedActive || nextUID != 1 {
		t.Fatalf("nextUID = %d, deletedActive = %v", nextUID, deletedActive)
	}
}

func TestBaiduPCSConfigStoreDeleteLastAccount(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pcs_config.json")
	data := `{
  "baidu_active_uid": 1,
  "baidu_user_list": [{"uid": 1, "name": "one", "cookies": "BDUSS=one"}]
}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewBaiduPCSConfigStore(path)
	nextUID, deletedActive, err := store.DeleteAccount(1)
	if err != nil {
		t.Fatal(err)
	}
	if !deletedActive || nextUID != 0 {
		t.Fatalf("nextUID = %d, deletedActive = %v", nextUID, deletedActive)
	}
}
