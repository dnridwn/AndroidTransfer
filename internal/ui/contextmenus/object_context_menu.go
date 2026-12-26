package contextmenus

import (
	"AndroidTransfer/internal/mtp"
	"encoding/json"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type ObjectContextMenu struct {
	cm              *application.ContextMenu
	onDownloadClick func(object mtp.FileObject)
	onDeleteClick   func(object mtp.FileObject)
}

func NewObjectContextMenu(app *application.App) *ObjectContextMenu {
	menu := &ObjectContextMenu{}

	cm := app.ContextMenu.New()
	cm.Add("Download").OnClick(func(ctx *application.Context) {
		obj := mtp.FileObject{}
		if err := json.Unmarshal([]byte(ctx.ContextMenuData()), &obj); err == nil {
			if menu.onDownloadClick != nil {
				menu.onDownloadClick(obj)
			}
		}
	})
	cm.Add("Delete").OnClick(func(ctx *application.Context) {
		obj := mtp.FileObject{}
		if err := json.Unmarshal([]byte(ctx.ContextMenuData()), &obj); err == nil {
			if menu.onDeleteClick != nil {
				menu.onDeleteClick(obj)
			}
		}
	})

	menu.cm = cm
	return menu
}

func (m *ObjectContextMenu) OnDownloadClick(onDownloadClick func(object mtp.FileObject)) *ObjectContextMenu {
	m.onDownloadClick = onDownloadClick
	return m
}

func (m *ObjectContextMenu) OnDeleteClick(onDeleteClick func(object mtp.FileObject)) *ObjectContextMenu {
	m.onDeleteClick = onDeleteClick
	return m
}

func (m *ObjectContextMenu) Ref() *application.ContextMenu {
	return m.cm
}
