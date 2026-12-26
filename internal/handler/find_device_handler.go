package handler

import (
	"AndroidTransfer/internal/mtp"
)

type FindDeviceHandler struct {
	m *mtp.Manager
}

func NewFindDeviceHandler(m *mtp.Manager) *FindDeviceHandler {
	return &FindDeviceHandler{
		m: m,
	}
}

func (h *FindDeviceHandler) Exec() (mtp.Device, mtp.Storage, error) {
	active, err := h.m.Active()
	if err != nil {
		return mtp.Device{}, mtp.Storage{}, err
	}

	device := active.Device()
	storage, err := active.Storage()
	if err != nil {
		return mtp.Device{}, mtp.Storage{}, err
	}

	return device, storage, nil
}
