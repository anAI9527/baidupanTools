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
	sessions := session.NewManager(baidu.NewPCSClient, session.NewDefaultStore())

	wailsApp := application.New(application.Options{
		Name:        "百度网盘工具",
		Description: "百度网盘批量文件工具",
		Services: []application.Service{
			application.NewService(app.NewAccountService(sessions)),
			application.NewService(app.NewDeleteService(sessions)),
			application.NewService(app.NewFileService(sessions)),
			application.NewService(app.NewRecycleService(sessions)),
			application.NewService(app.NewRenameService(sessions)),
			application.NewService(app.NewShareService(sessions)),
			application.NewService(app.NewTransferService(sessions)),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	window := wailsApp.Window.NewWithOptions(newWindowOptions())
	window.UnMaximise()

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}

func newWindowOptions() application.WebviewWindowOptions {
	return application.WebviewWindowOptions{
		Title:            "百度网盘工具",
		Width:            1040,
		Height:           620,
		MinWidth:         760,
		MinHeight:        520,
		StartState:       application.WindowStateNormal,
		InitialPosition:  application.WindowCentered,
		BackgroundColour: application.NewRGB(245, 247, 250),
		URL:              "/",
	}
}
