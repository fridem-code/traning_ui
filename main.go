package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"todo-wails/internal/app"
)

//go:embed frontend/dist
var assets embed.FS

func main() {
	// Создаём App — он содержит всю бизнес-логику, доступную frontend
	todoApp := app.NewApp()

	err := wails.Run(&options.App{
		Title:  "Todo App",
		Width:  900,
		Height: 650,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 18, G: 18, B: 18, A: 1},
		OnStartup:        todoApp.Startup,
		Bind: []interface{}{
			todoApp,
		},
	})
	if err != nil {
		panic(err)
	}
}
