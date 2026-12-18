package main

import (
	"embed"
	"log"
	_ "time/tzdata"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/xydojhuk/Kosmika/internal/appconfig"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:         appconfig.Name,
		Width:         1200,
		Height:        800,
		MinWidth:      900,
		MinHeight:     620,
		Frameless:     true,
		DisableResize: false,

		AssetServer: &assetserver.Options{
			Assets: assets,
		},

		BackgroundColour: &options.RGBA{
			R: 255,
			G: 255,
			B: 255,
			A: 255,
		},

		CSSDragProperty: "--wails-draggable",
		CSSDragValue:    "drag",

		OnStartup:  app.startup,
		OnShutdown: app.shutdown,

		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		log.Fatal("Failed to start Wails: ", err)
	}
}
