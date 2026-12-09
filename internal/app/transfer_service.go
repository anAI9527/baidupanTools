package app

import (
	"fmt"
	"path"
	"strings"

	"github.com/anAI9527/baidupanTools/internal/session"
)

type TransferResult struct {
	Name              string `json:"name"`
	Path              string `json:"path"`
	TargetCreated     bool   `json:"targetCreated"`
	CollectionCreated bool   `json:"collectionCreated"`
}

type TransferService struct {
	sessions *session.Manager
}

func NewTransferService(manager *session.Manager) *TransferService {
	return &TransferService{sessions: manager}
}

func (s *TransferService) TransferShare(link, password, targetDirectory string, collect bool) (TransferResult, error) {
	link = strings.TrimSpace(link)
	if link == "" {
		return TransferResult{}, fmt.Errorf("分享链接不能为空")
	}
	targetDirectory = path.Clean(strings.TrimSpace(targetDirectory))
	if targetDirectory == "." || !strings.HasPrefix(targetDirectory, "/") {
		return TransferResult{}, fmt.Errorf("目标目录必须是网盘绝对路径")
	}
	client, err := s.sessions.Current()
	if err != nil {
		return TransferResult{}, err
	}
	info, err := client.TransferShare(link, strings.TrimSpace(password), targetDirectory, collect)
	if err != nil {
		return TransferResult{}, err
	}
	return TransferResult{
		Name:              info.Name,
		Path:              info.Path,
		TargetCreated:     info.TargetCreated,
		CollectionCreated: info.CollectionCreated,
	}, nil
}
