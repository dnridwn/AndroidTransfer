package main

import (
	"AndroidTransfer/internal/events"
	"AndroidTransfer/internal/handler"
	"AndroidTransfer/internal/mtp"
	"AndroidTransfer/internal/mtpfs"
	"AndroidTransfer/internal/ui/contextmenus"
	"AndroidTransfer/internal/ui/dialogs"
	"AndroidTransfer/internal/ui/windows"
	"AndroidTransfer/services"
	"embed"

	"log"

	"github.com/ganeshrvel/usb"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	objectDeletedEvent = events.ObjectDeleted
	uploadDoneSignal   = events.UploadDone
	downloadDoneSignal = events.DownloadDone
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

	gateway := mtpfs.NewGateway(usb.NewContext())
	manager := mtp.NewManager(gateway)

	// handlers
	findDeviceHandler := handler.NewFindDeviceHandler(manager)
	listDirHandler := handler.NewListDirHandler(manager)
	deleteHandler := handler.NewDeleteObjectHandler(manager, objectDeletedEvent)
	downloadObjectsHandler := handler.NewDownloadObjectsHandler(manager, downloadDoneSignal)
	uploadObjectsHandler := handler.NewUploadObjectsHandler(manager, uploadDoneSignal)

	// ui - dialog
	deleteObjectDialog := dialogs.NewDeleteObjectDialog(app).
		OnCancel(func() {}).
		OnConfirm(func(object mtp.FileObject) {
			deleteHandler.Exec(object.ID)
		})
	selectDestinationDialog := dialogs.NewSelectDestinationDialog(app)
	selectSourcesDialog := dialogs.NewSelectSourcesDialog(app)
	objectContextMenu := contextmenus.NewObjectContextMenu(app).
		OnDownloadClick(func(object mtp.FileObject) {
			dest, err := selectDestinationDialog.Select()
			if err == nil {
				downloadObjectsHandler.Exec(dest, []uint32{object.ID})
			}
		}).
		OnDeleteClick(func(object mtp.FileObject) {
			deleteObjectDialog.Show(object)
		})

	// Binding Services
	mtpService := services.NewMTPService(
		findDeviceHandler,
		listDirHandler,
		uploadObjectsHandler,
		selectSourcesDialog,
	)

	app.RegisterService(application.NewService(mtpService))
	app.ContextMenu.Add("object-context-menu", objectContextMenu.Ref())
	_ = windows.NewMainWindow(app)

	app.OnShutdown(func() {
		gateway.Release()
	})

	err := app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
