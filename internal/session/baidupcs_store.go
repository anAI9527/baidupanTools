package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const baiduPCSConfigName = "pcs_config.json"

type baiduPCSConfig struct {
	ActiveUID uint64            `json:"baidu_active_uid"`
	Users     []baiduPCSAccount `json:"baidu_user_list"`
}

type baiduPCSAccount struct {
	UID     uint64 `json:"uid"`
	BDUSS   string `json:"bduss"`
	STOKEN  string `json:"stoken"`
	Cookies string `json:"cookies"`
}

type BaiduPCSConfigStore struct {
	path string
}

func NewBaiduPCSConfigStore(path string) Store {
	return &BaiduPCSConfigStore{path: path}
}

func (s *BaiduPCSConfigStore) Load() (string, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}

	var config baiduPCSConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return "", fmt.Errorf("解析 BaiduPCS-Go 配置失败: %w", err)
	}
	for _, user := range config.Users {
		if user.UID == config.ActiveUID {
			cookie := mergeCookie(user.Cookies, user.BDUSS, user.STOKEN)
			if cookie == "" {
				return "", ErrNotFound
			}
			return cookie, nil
		}
	}
	return "", ErrNotFound
}

func (s *BaiduPCSConfigStore) Save(string) error {
	return errors.New("BaiduPCS-Go 配置为只读兼容")
}

func (s *BaiduPCSConfigStore) Delete() error {
	return nil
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

	executable, err := os.Executable()
	if err == nil {
		legacy := filepath.Join(filepath.Dir(executable), baiduPCSConfigName)
		if _, statErr := os.Stat(legacy); statErr == nil {
			return legacy, nil
		}
	}

	if runtime.GOOS == "windows" {
		if dir := os.Getenv("APPDATA"); dir != "" {
			return filepath.Join(dir, "BaiduPCS-Go", baiduPCSConfigName), nil
		}
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "BaiduPCS-Go", baiduPCSConfigName), nil
}

func AppConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "BaiduPanTools", "session.json"), nil
}
