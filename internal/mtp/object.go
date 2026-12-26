package mtp

import (
	"time"
)

type Format string

const (
	FormatFolder  Format = "Folder"
	FormatImage   Format = "Image"
	FormatAudio   Format = "Audio"
	FormatVideo   Format = "Video"
	FormatText    Format = "Text"
	FormatUnknown Format = "Unknown"
)

type FileObject struct {
	ID               uint32    `json:"id"`
	Name             string    `json:"name"`
	Format           Format    `json:"format"`
	Size             uint64    `json:"size"`
	ModificationDate time.Time `json:"modification_date"`
}
