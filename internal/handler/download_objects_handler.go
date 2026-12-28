package handler

import (
	"AndroidTransfer/internal/events"
	"AndroidTransfer/internal/mtp"
	"AndroidTransfer/internal/progress"
)

type DownloadObjectsHandler struct {
	m                     *mtp.Manager
	updateProgressNotifer events.Event[events.ProgressUpdateData]
	doneNotifier          events.Signal
}

func NewDownloadObjectsHandler(m *mtp.Manager, updateProgressNotifer events.Event[events.ProgressUpdateData], doneNotifier events.Signal) *DownloadObjectsHandler {
	return &DownloadObjectsHandler{
		m:                     m,
		updateProgressNotifer: updateProgressNotifer,
		doneNotifier:          doneNotifier,
	}
}

func (h *DownloadObjectsHandler) Exec(dest string, ids []uint32) error {
	active, err := h.m.Active()
	if err != nil {
		return err
	}

	p := progress.NewProgress(
		func(totalFiles, processedFiles, totalSize, sent uint64) {
			h.updateProgressNotifer.Emit(events.ProgressUpdateData{
				Total: totalSize,
				Sent:  sent,
			})
		},
	)

	if err := active.Download(dest, ids, p); err != nil {
		return err
	}

	h.doneNotifier.Emit()
	return nil
}
