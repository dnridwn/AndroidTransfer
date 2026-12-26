package handler

import (
	"AndroidTransfer/internal/events"
	"AndroidTransfer/internal/mtp"
	"AndroidTransfer/internal/progress"
)

type DownloadObjectsHandler struct {
	m        *mtp.Manager
	notifier events.Signal
}

func NewDownloadObjectsHandler(m *mtp.Manager, notifier events.Signal) *DownloadObjectsHandler {
	return &DownloadObjectsHandler{
		m:        m,
		notifier: notifier,
	}
}

func (h *DownloadObjectsHandler) Exec(dest string, ids []uint32) error {
	active, err := h.m.Active()
	if err != nil {
		return err
	}

	p := progress.NewProgress(
		func(totalFiles, processedFiles, totalSize, sent uint64) {
			// TODO: feedback progress to user
		},
	)

	if err := active.Download(dest, ids, p); err != nil {
		return err
	}

	h.notifier.Emit()
	return nil
}
