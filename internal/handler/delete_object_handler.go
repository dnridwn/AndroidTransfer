package handler

import (
	"AndroidTransfer/internal/events"
	"AndroidTransfer/internal/mtp"
)

type DeleteObjectHandler struct {
	m        *mtp.Manager
	notifier events.Event[events.ObjectDeletedData]
}

func NewDeleteObjectHandler(m *mtp.Manager, notifier events.Event[events.ObjectDeletedData]) *DeleteObjectHandler {
	return &DeleteObjectHandler{
		m:        m,
		notifier: notifier,
	}
}

func (h *DeleteObjectHandler) Exec(id uint32) error {
	active, err := h.m.Active()
	if err != nil {
		return err
	}

	if err := active.DeleteObject(id); err != nil {
		return err
	}

	h.notifier.Emit(events.ObjectDeletedData{ID: id})
	return nil
}
