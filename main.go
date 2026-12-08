package main

import (
	"embed"
	"log"

	"github.com/anAI9527/baidupanTools/internal/app"
	"github.com/anAI9527/baidupanTools/internal/baidu"
	"github.com/anAI9527/baidupanTools/internal/session"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	sessions := session.NewManager(baidu.NewPCSClient, session.NewKeyringStore())

	wailsApp := application.New(application.Options{
		Name:        "百度网盘工具",
		Description: "百度网盘批量文件工具",
		Services: []application.Service{
			application.NewService(app.NewAccountService(sessions)),
			application.NewService(app.NewRenameService(sessions)),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "百度网盘工具",
		Width:            1180,
		Height:           760,
		BackgroundColour: application.NewRGB(245, 247, 250),
		URL:              "/",
	})

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}
