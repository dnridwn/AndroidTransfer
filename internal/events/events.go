package events

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

type ObjectDeletedData struct {
	ID uint32 `json:"id"`
}

const (
	ObjectDeleted Event[ObjectDeletedData] = "object:deleted"
	UploadDone    Signal                   = "upload:done"
	DownloadDone  Signal                   = "download:done"
)

func init() {
	application.RegisterEvent[ObjectDeletedData](string(ObjectDeleted))
}
