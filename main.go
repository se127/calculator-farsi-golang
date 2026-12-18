package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	service := NewCalculatorService()

	// Wails applies the window theme only at creation, so seed it from the saved theme.
	windowTheme := application.Light
	if service.GetState().Theme == "dark" {
		windowTheme = application.Dark
	}

	app := application.New(application.Options{
		Name:        "Calculator Farsi",
		Description: "ماشین حساب فارسی",
		Services: []application.Service{
			application.NewService(service),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "ماشین حساب",
		Width:     420,
		Height:    700,
		MinWidth:  380,
		MinHeight: 620,
		Windows: application.WindowsWindow{
			DisableMenu: true,
			Theme:       windowTheme,
		},
		BackgroundColour: application.NewRGB(243, 243, 243),
		URL:              "/",
	})
	service.attachWindow(win)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
