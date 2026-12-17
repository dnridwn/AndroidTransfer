package main

import (
	"AndroidTransfer/internal/mtp/libmtp"
	"embed"
	"sync"

	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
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

	mainWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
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

	mainWindow.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		files := event.Context().DroppedFiles()
		app.Event.Emit("files-dropped", map[string]any{
			"files": files,
		})
	})

	err := app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
