package dialogs

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

type ProgressDialog struct {
	w *application.WebviewWindow
}

func NewProgressDialog(app *application.App) *ProgressDialog {
	w := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Progress",
		Width:  400,
		Height: 150,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour:    application.NewRGBA(27, 38, 54, 1),
		URL:                 "/#/progress",
		CloseButtonState:    application.ButtonDisabled,
		MaximiseButtonState: application.ButtonDisabled,
		AlwaysOnTop:         true,
		Hidden:              true,
	})

	return &ProgressDialog{
		w: w,
	}
}

func (d *ProgressDialog) Show() {
	d.w.Show()
}

func (d *ProgressDialog) Hide() {
	d.w.Hide()
}
