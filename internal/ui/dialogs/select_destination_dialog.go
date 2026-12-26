package dialogs

import "github.com/wailsapp/wails/v3/pkg/application"

type SelectDestinationDialog struct {
	dialog *application.OpenFileDialogStruct
}

func NewSelectDestinationDialog(app *application.App) *SelectDestinationDialog {
	d := app.Dialog.
		OpenFile().
		CanChooseFiles(false).
		CanChooseDirectories(true).
		CanCreateDirectories(true)
	return &SelectDestinationDialog{
		dialog: d,
	}
}

func (d *SelectDestinationDialog) Select() (string, error) {
	return d.dialog.PromptForSingleSelection()
}
