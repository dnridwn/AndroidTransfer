package handler

import (
	"AndroidTransfer/internal/events"
	"AndroidTransfer/internal/fs"
	"AndroidTransfer/internal/mtp"
	"AndroidTransfer/internal/progress"
)

type UploadObjectsHandler struct {
	m                     *mtp.Manager
	updateProgressNotifer events.Event[events.ProgressUpdateData]
	doneNotifier          events.Signal
}

func NewUploadObjectsHandler(m *mtp.Manager, updateProgressNotifer events.Event[events.ProgressUpdateData], doneNotifier events.Signal) *UploadObjectsHandler {
	return &UploadObjectsHandler{
		m:                     m,
		updateProgressNotifer: updateProgressNotifer,
		doneNotifier:          doneNotifier,
	}
}

func (h *UploadObjectsHandler) Exec(parentID uint32, sources []string) error {
	active, err := h.m.Active()
	if err != nil {
		return err
	}

	files := []*fs.FileTree{}
	defer func() {
		for _, file := range files {
			file.Close()
		}
	}()

	for _, path := range sources {
		file, err := fs.Tree(path)
		if err != nil {
			return err
		}

		files = append(files, file)
	}

	p := progress.NewProgress(
		func(totalFiles, processedFiles, totalSize, sent uint64) {
			h.updateProgressNotifer.Emit(events.ProgressUpdateData{
				Total: totalSize,
				Sent:  sent,
			})
		},
	)

	var totalFiles, totalSize uint64
	for _, file := range files {
		scanFileTree(file, &totalFiles, &totalSize)
	}
	p.SetTotal(totalFiles, totalSize)

	if err := active.Upload(parentID, files, p); err != nil {
		return err
	}

	h.doneNotifier.Emit()
	return nil
}

func scanFileTree(file *fs.FileTree, totalFiles, totalSize *uint64) {
	if !file.IsDir {
		*totalFiles += 1
		*totalSize += uint64(file.Size)
		return
	}

	if len(file.Subs) > 0 {
		for _, sub := range file.Subs {
			scanFileTree(sub, totalFiles, totalSize)
		}
	}
}
