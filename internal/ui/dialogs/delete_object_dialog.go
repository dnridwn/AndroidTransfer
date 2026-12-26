package dialogs

import (
	"AndroidTransfer/internal/mtp"
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type DeleteObjectDialog struct {
	dialog    *application.MessageDialog
	onCancel  func()
	onConfirm func(object mtp.FileObject)
}

func NewDeleteObjectDialog(
	app *application.App,
) *DeleteObjectDialog {
	d := app.Dialog.Question().SetTitle("Confirmation")
	return &DeleteObjectDialog{
		dialog: d,
	}
}

func (d *DeleteObjectDialog) OnCancel(onCancel func()) *DeleteObjectDialog {
	d.onCancel = onCancel
	return d
}

func (d *DeleteObjectDialog) OnConfirm(onConfirm func(object mtp.FileObject)) *DeleteObjectDialog {
	d.onConfirm = onConfirm
	return d
}

func (d *DeleteObjectDialog) Show(object mtp.FileObject) {
	d.dialog.Buttons = []*application.Button{}

	d.dialog.
		AddButton("Cancel").
		SetAsCancel().
		OnClick(d.onCancel)

	d.dialog.
		AddButton("Delete").
		SetAsDefault().
		OnClick(func() {
			d.onConfirm(object)
		})

	d.dialog.SetMessage(
		fmt.Sprintf("Are you sure want to delete \"%s\"?", object.Name),
	).Show()
}
