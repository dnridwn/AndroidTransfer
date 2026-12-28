package events

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

type ObjectDeletedData struct {
	ID uint32 `json:"id"`
}

type ProgressUpdateData struct {
	Total uint64 `json:"total"`
	Sent  uint64 `json:"sent"`
}

const (
	ObjectDeleted  Event[ObjectDeletedData]  = "object:deleted"
	UploadDone     Signal                    = "upload:done"
	DownloadDone   Signal                    = "download:done"
	ProgressUpdate Event[ProgressUpdateData] = "progress:update"
)

func init() {
	application.RegisterEvent[ObjectDeletedData](string(ObjectDeleted))
}
