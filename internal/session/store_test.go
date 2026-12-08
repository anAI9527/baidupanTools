package session

import (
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
