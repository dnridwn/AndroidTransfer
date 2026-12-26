package mtp

import (
	"AndroidTransfer/internal/fs"
	"AndroidTransfer/internal/progress"
)

type Session interface {
	Open() error
	Close() error
	Device() Device
	Storage() (Storage, error)
	SelectStorage(storageID uint32) error
	ListDir(parentID uint32) ([]FileObject, error)
	DeleteObject(objectID uint32) error
	Upload(parentID uint32, files []*fs.FileTree, p *progress.Progress) error
	Download(dest string, ids []uint32, p *progress.Progress) error
}
