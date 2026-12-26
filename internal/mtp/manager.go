package mtp

import (
	"errors"
)

type Gateway interface {
	List() ([]Device, error)
	Select(d Device, storageID uint32) (Session, error)
}

type Manager struct {
	gateway Gateway
	active  Session
}

func NewManager(gateway Gateway) *Manager {
	return &Manager{
		gateway: gateway,
	}
}

func (m *Manager) Active() (Session, error) {
	if m.active != nil {
		return m.active, nil
	}

	devices, err := m.gateway.List()
	if err != nil {
		return nil, err
	}

	if len(devices) > 0 {
		device := devices[0]
		storage := device.Storages[0]
		sess, err := m.gateway.Select(device, storage.ID)
		if err != nil {
			return nil, err
		}
		m.active = sess
		return m.active, nil
	}

	return nil, errors.New("no active device")
}
