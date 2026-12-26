package dialogs

import "github.com/wailsapp/wails/v3/pkg/application"

type SelectSourcesDialog struct {
	dialog *application.OpenFileDialogStruct
}

func NewSelectSourcesDialog(app *application.App) *SelectSourcesDialog {
	d := app.Dialog.
		OpenFile().
		CanChooseDirectories(true)
	return &SelectSourcesDialog{
		dialog: d,
	}
}

func (d *SelectSourcesDialog) Select() ([]string, error) {
	return d.dialog.PromptForMultipleSelection()
}
