package main

import (
	"embed"
	"log"

	"plotgot/backend"

	"github.com/wailsapp/wails/v3/pkg/application"
	wailslog "github.com/wailsapp/wails/v3/pkg/services/log"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := application.New(application.Options{
		Name: "Plotgot",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.RegisterService(application.NewService(&backend.StoryService{}))
	app.RegisterService(application.NewService(backend.NewChapterService(app.Logger)))
	app.RegisterService(application.NewService(&backend.SettingsService{}))
	app.RegisterService(application.NewService(wailslog.NewWithConfig(&wailslog.Config{Logger: app.Logger})))

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Plotgot",
		Width:            1024,
		Height:           768,
		Frameless:        true,
		BackgroundColour: application.NewRGB(27, 38, 54), // detect the theme and set it accordingly
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
