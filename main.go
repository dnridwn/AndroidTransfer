package main

import (
	"AndroidTransfer/internal/mtp/libmtp"
	"embed"
	"sync"

	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := application.New(application.Options{
		Name:        "AndroidTransfer",
		Description: "",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	usbCommMutex := sync.Mutex{}
	mtpdriver := libmtp.NewLibMTP(&usbCommMutex)
	mtpService := NewMTPService(app, mtpdriver)

	app.RegisterService(application.NewService(mtpService))

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "AndroidTransfer",
		Width:  1000,
		Height: 618,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGBA(27, 38, 54, 1),
		URL:              "/",
		EnableFileDrop:   true,
	})

	err := app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
