package baidu

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	shareLinkPattern = regexp.MustCompile(`https?://pan\.baidu\.com/(?:s/[0-9A-Za-z_-]+|share/init\?surl=[0-9A-Za-z_-]+)(?:\?[^\s，。；）)]*)?`)
	shareCodePattern = regexp.MustCompile(`(?:提取码|密码)\s*[:：]?\s*([0-9A-Za-z]{4})`)
)

func (c *pcsClient) TransferShare(link, password, targetDirectory string, collect bool) (TransferInfo, error) {
	feature, code, err := parseShareReference(link, password)
	if err != nil {
		return TransferInfo{}, err
	}
	targetDirectory = path.Clean(targetDirectory)
	targetCreated, err := c.EnsureDirectory(targetDirectory)
	if err != nil {
		return TransferInfo{}, err
	}

	tokens := c.api.AccessSharePage(feature, true)
	if tokens["ErrMsg"] != "0" {
		return TransferInfo{}, fmt.Errorf("访问分享页失败: %s", shareError(tokens))
	}
	verifyURL := c.api.GenerateShareQueryURL("verify", map[string]string{
		"shareid":    tokens["shareid"],
		"time":       strconv.FormatInt(time.Now().UnixMilli(), 10),
		"clienttype": "1",
		"uk":         tokens["share_uk"],
	}).String()
	verified := c.api.PostShareQuery(verifyURL, link, map[string]string{
		"pwd":       code,
		"vcode":     "null",
		"vcode_str": "null",
		"bdstoken":  tokens["bdstoken"],
	})
	if verified["ErrMsg"] != "0" {
		return TransferInfo{}, fmt.Errorf("提取码验证失败: %s", shareError(verified))
	}

	c.api.UpdatePCSCookies(true)
	tokens = c.api.AccessSharePage(feature, false)
	if tokens["ErrMsg"] != "0" {
		return TransferInfo{}, fmt.Errorf("刷新分享页失败: %s", shareError(tokens))
	}
	listURL := c.api.GenerateShareQueryURL("list", map[string]string{
		"bdstoken": tokens["bdstoken"],
		"root":     "1",
		"web":      "5",
		"app_id":   "266719",
		"shorturl": strings.TrimPrefix(feature, "1"),
		"channel":  "chunlei",
	}).String()
	transfer := c.api.ExtractShareInfo(listURL, tokens["shareid"], tokens["share_uk"], tokens["bdstoken"])
	if transfer["ErrMsg"] != "success" {
		return TransferInfo{}, fmt.Errorf("读取分享内容失败: %s", shareError(transfer))
	}

	transferPath := targetDirectory
	collectionCreated := false
	if transfer["item_num"] != "1" && collect {
		name := strings.TrimSpace(transfer["filename"])
		if name == "" {
			name = "转存文件"
		}
		transferPath = path.Join(targetDirectory, name+"等文件")
		collectionCreated, err = c.EnsureDirectory(transferPath)
		if err != nil {
			return TransferInfo{}, err
		}
	}
	transfer["path"] = transferPath
	transfer["referer"] = "https://pan.baidu.com/s/" + feature
	c.api.UpdatePCSCookies(true)
	response := c.api.GenerateRequestQuery("POST", transfer)
	if response["ErrNo"] != "0" {
		return TransferInfo{}, fmt.Errorf("转存失败: %s", shareError(response))
	}
	return TransferInfo{
		Name:              path.Base(transferPath),
		Path:              transferPath,
		TargetCreated:     targetCreated,
		CollectionCreated: collectionCreated,
	}, nil
}

func parseShareReference(link, password string) (feature, code string, err error) {
	match := shareLinkPattern.FindString(link)
	if match == "" {
		return "", "", fmt.Errorf("分享链接格式无效")
	}
	parsed, err := url.Parse(match)
	if err != nil {
		return "", "", fmt.Errorf("分享链接格式无效: %w", err)
	}
	feature = path.Base(strings.TrimSuffix(parsed.Path, "/"))
	if feature == "init" {
		feature = "1" + parsed.Query().Get("surl")
	}
	if len(feature) < 2 || len(feature) > 23 || feature[0] != '1' {
		return "", "", fmt.Errorf("分享链接格式无效")
	}

	code = strings.TrimSpace(password)
	if code == "" {
		code = parsed.Query().Get("pwd")
	}
	if code == "" {
		if match := shareCodePattern.FindStringSubmatch(link); len(match) == 2 {
			code = match[1]
		}
	}
	if len(code) != 4 {
		return "", "", fmt.Errorf("提取码应为 4 位")
	}
	return feature, code, nil
}

func shareError(values map[string]string) string {
	for _, key := range []string{"ErrMsg", "ErrNo"} {
		if value := strings.TrimSpace(values[key]); value != "" {
			return value
		}
	}
	return "未知错误"
}
