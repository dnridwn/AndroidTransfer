package handler

import (
	"AndroidTransfer/internal/mtp"
)

type ListDirHandler struct {
	m *mtp.Manager
}

func NewListDirHandler(m *mtp.Manager) *ListDirHandler {
	return &ListDirHandler{
		m: m,
	}
}

func (h *ListDirHandler) Exec(parentID uint32) ([]mtp.FileObject, error) {
	active, err := h.m.Active()
	if err != nil {
		return nil, err
	}

	return active.ListDir(parentID)
}
