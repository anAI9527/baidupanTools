package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

const baiduPCSConfigName = "pcs_config.json"

type Account struct {
	UID    uint64 `json:"uid"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

type AccountCredential struct {
	UID     uint64
	Name    string
	BDUSS   string
	STOKEN  string
	Cookies string
	Workdir string
}

type BaiduPCSConfigStore struct {
	path string
	mu   sync.Mutex
}

func NewBaiduPCSConfigStore(path string) *BaiduPCSConfigStore {
	return &BaiduPCSConfigStore{path: path}
}

func (s *BaiduPCSConfigStore) Load() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, err := readBaiduPCSConfig(s.path)
	if err != nil {
		return "", err
	}
	return activeCookie(config)
}

func (s *BaiduPCSConfigStore) Save(string) error {
	return errors.New("BaiduPCS-Go 配置需要账号信息，请使用 Upsert")
}

func (s *BaiduPCSConfigStore) Delete() error {
	return nil
}

func (s *BaiduPCSConfigStore) ListAccounts() ([]Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, err := readBaiduPCSConfig(s.path)
	if err != nil {
		return nil, err
	}
	activeUID := uintValue(config["baidu_active_uid"])
	users := userMaps(config)
	accounts := make([]Account, 0, len(users))
	for _, user := range users {
		accounts = append(accounts, Account{
			UID:    uintValue(user["uid"]),
			Name:   stringValue(user["name"]),
			Active: uintValue(user["uid"]) == activeUID,
		})
	}
	return accounts, nil
}

func (s *BaiduPCSConfigStore) CookieForUID(uid uint64) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, err := readBaiduPCSConfig(s.path)
	if err != nil {
		return "", err
	}
	for _, user := range userMaps(config) {
		if uintValue(user["uid"]) != uid {
			continue
		}
		cookie := mergeCookie(
			stringValue(user["cookies"]),
			stringValue(user["bduss"]),
			stringValue(user["stoken"]),
		)
		if cookie == "" {
			return "", ErrNotFound
		}
		return cookie, nil
	}
	return "", ErrNotFound
}

func (s *BaiduPCSConfigStore) Upsert(credential AccountCredential) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, err := readBaiduPCSConfig(s.path)
	if err != nil {
		return err
	}

	users := userMaps(config)
	found := false
	for index, user := range users {
		if uintValue(user["uid"]) != credential.UID {
			continue
		}
		found = true
		mergeCredential(user, credential)
		users[index] = user
	}
	if !found {
		users = append(users, newUserMap(credential))
	}
	config["baidu_active_uid"] = credential.UID
	config["baidu_user_list"] = mapsToInterfaces(users)
	return writeBaiduPCSConfig(s.path, config)
}

func (s *BaiduPCSConfigStore) SetActive(uid uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, err := readBaiduPCSConfig(s.path)
	if err != nil {
		return err
	}
	for _, user := range userMaps(config) {
		if uintValue(user["uid"]) == uid {
			config["baidu_active_uid"] = uid
			return writeBaiduPCSConfig(s.path, config)
		}
	}
	return ErrNotFound
}

func (s *BaiduPCSConfigStore) DeleteAccount(uid uint64) (nextUID uint64, deletedActive bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, err := readBaiduPCSConfig(s.path)
	if err != nil {
		return 0, false, err
	}

	activeUID := uintValue(config["baidu_active_uid"])
	users := userMaps(config)
	remaining := make([]map[string]any, 0, len(users))
	found := false
	for _, user := range users {
		if uintValue(user["uid"]) == uid {
			found = true
			continue
		}
		remaining = append(remaining, user)
	}
	if !found {
		return activeUID, false, ErrNotFound
	}

	deletedActive = activeUID == uid
	nextUID = activeUID
	if deletedActive {
		nextUID = 0
		if len(remaining) > 0 {
			nextUID = uintValue(remaining[0]["uid"])
		}
	}
	config["baidu_active_uid"] = nextUID
	config["baidu_user_list"] = mapsToInterfaces(remaining)
	return nextUID, deletedActive, writeBaiduPCSConfig(s.path, config)
}

func readBaiduPCSConfig(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return defaultBaiduPCSConfig(), nil
	}
	if err != nil {
		return nil, err
	}

	var config map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("解析 BaiduPCS-Go 配置失败: %w", err)
	}
	return config, nil
}

func writeBaiduPCSConfig(path string, config map[string]any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}

	if existing, err := os.ReadFile(path); err == nil {
		if err := os.WriteFile(path+".bak", existing, 0o600); err != nil {
			return err
		}
	}

	data, err := json.MarshalIndent(config, "", " ")
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".pcs_config-*")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err := temp.Chmod(0o600); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tempPath, path); err != nil {
		if removeErr := os.Remove(path); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			return err
		}
		return os.Rename(tempPath, path)
	}
	return nil
}

func activeCookie(config map[string]any) (string, error) {
	activeUID := uintValue(config["baidu_active_uid"])
	for _, user := range userMaps(config) {
		if uintValue(user["uid"]) != activeUID {
			continue
		}
		cookie := mergeCookie(
			stringValue(user["cookies"]),
			stringValue(user["bduss"]),
			stringValue(user["stoken"]),
		)
		if cookie == "" {
			return "", ErrNotFound
		}
		return cookie, nil
	}
	return "", ErrNotFound
}

func userMaps(config map[string]any) []map[string]any {
	raw, _ := config["baidu_user_list"].([]any)
	users := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		if user, ok := item.(map[string]any); ok {
			users = append(users, user)
		}
	}
	return users
}

func mapsToInterfaces(users []map[string]any) []any {
	result := make([]any, len(users))
	for index, user := range users {
		result[index] = user
	}
	return result
}

func newUserMap(credential AccountCredential) map[string]any {
	workdir := credential.Workdir
	if workdir == "" {
		workdir = "/"
	}
	name := credential.Name
	if name == "" {
		name = fmt.Sprintf("用户%d", credential.UID)
	}
	return map[string]any{
		"uid":         credential.UID,
		"name":        name,
		"sex":         "unknown",
		"age":         0,
		"bduss":       credential.BDUSS,
		"ptoken":      "",
		"stoken":      credential.STOKEN,
		"baiduid":     "",
		"sboxtkn":     "",
		"cookies":     credential.Cookies,
		"accesstoken": "",
		"workdir":     workdir,
	}
}

func mergeCredential(user map[string]any, credential AccountCredential) {
	if credential.Name != "" {
		user["name"] = credential.Name
	}
	if stringValue(user["name"]) == "" {
		user["name"] = fmt.Sprintf("用户%d", credential.UID)
	}
	user["bduss"] = credential.BDUSS
	user["stoken"] = credential.STOKEN
	user["cookies"] = credential.Cookies
	if credential.Workdir != "" {
		user["workdir"] = credential.Workdir
	} else if stringValue(user["workdir"]) == "" {
		user["workdir"] = "/"
	}
}

func uintValue(value any) uint64 {
	switch typed := value.(type) {
	case json.Number:
		parsed, _ := typed.Int64()
		return uint64(parsed)
	case float64:
		return uint64(typed)
	case int:
		return uint64(typed)
	case int64:
		return uint64(typed)
	case uint64:
		return typed
	default:
		return 0
	}
}

func stringValue(value any) string {
	text, _ := value.(string)
	return text
}

func mergeCookie(cookies, bduss, stoken string) string {
	parts := make([]string, 0, 2)
	if cookies != "" {
		parts = append(parts, strings.TrimRight(cookies, "; "))
	}
	if bduss != "" && !strings.Contains(cookies, "BDUSS=") {
		parts = append(parts, "BDUSS="+bduss)
	}
	if stoken != "" && !strings.Contains(cookies, "STOKEN=") {
		parts = append(parts, "STOKEN="+stoken)
	}
	return strings.Join(parts, "; ")
}

func defaultBaiduPCSConfig() map[string]any {
	saveDir, _ := os.UserHomeDir()
	saveDir = filepath.Join(saveDir, "Downloads")
	return map[string]any{
		"baidu_active_uid":     uint64(0),
		"baidu_user_list":      []any{},
		"appid":                266719,
		"cache_size":           65536,
		"max_parallel":         1,
		"max_upload_parallel":  4,
		"max_download_load":    1,
		"max_upload_load":      4,
		"max_download_rate":    0,
		"max_upload_rate":      0,
		"user_agent":           "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_13_2) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/63.0.3239.132 Safari/537.36",
		"pcs_ua":               "",
		"pcs_addr":             "pcs.baidu.com",
		"pan_ua":               "netdisk;P2SP;3.0.0.8;netdisk;11.12.3;ANG-AN00;android-android;10.0;JSbridge4.4.0;jointBridge;1.1.0;",
		"savedir":              saveDir,
		"enable_https":         true,
		"fix_pcs_addr":         false,
		"force_login_username": "",
		"proxy":                "",
		"proxy_hostnames":      "",
		"local_addrs":          "",
		"no_check":             true,
		"ignore_illegal":       true,
		"u_policy":             "skip",
	}
}

func BaiduPCSConfigPath() (string, error) {
	if dir := os.Getenv("BAIDUPCS_GO_CONFIG_DIR"); dir != "" {
		if filepath.IsAbs(dir) {
			return filepath.Join(dir, baiduPCSConfigName), nil
		}
		executable, err := os.Executable()
		if err != nil {
			return "", err
		}
		return filepath.Join(filepath.Dir(executable), dir, baiduPCSConfigName), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return defaultBaiduPCSConfigPath(runtime.GOOS, os.Getenv("APPDATA"), home)
}

func defaultBaiduPCSConfigPath(goos, appData, home string) (string, error) {
	var base string
	switch goos {
	case "windows":
		if appData == "" {
			return "", errors.New("APPDATA 未设置，无法定位 BaiduPCS-Go 配置")
		}
		base = appData
	default:
		if home == "" {
			return "", errors.New("HOME 未设置，无法定位 BaiduPCS-Go 配置")
		}
		base = path.Join(filepath.ToSlash(home), ".config")
	}
	base = strings.ReplaceAll(filepath.ToSlash(base), `\`, "/")
	return filepath.FromSlash(path.Join(base, "BaiduPCS-Go", baiduPCSConfigName)), nil
}

func AppConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "BaiduPanTools", "session.json"), nil
}
