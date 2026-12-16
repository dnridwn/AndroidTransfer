package main

import (
	"AndroidTransfer/internal/mtp"
	"context"
	"errors"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type DeviceOutput struct {
	SerialNumber string `json:"serial_number"`
	Name         string `json:"name"`
}

type StorageOutput struct {
	ID                 uint32 `json:"id"`
	DeviceSerialNumber string `json:"device_serial_number"`
	Name               string `json:"name"`
	MaxCapacity        uint64 `json:"max_capacity"`
	FreeSpace          uint64 `json:"free_space"`
}

type ObjectOutput struct {
	ID                 uint32    `json:"id"`
	DeviceSerialNumber string    `json:"device_serial_number"`
	StorageID          uint32    `json:"storage_id"`
	Name               string    `json:"name"`
	Format             string    `json:"format"`
	Size               uint64    `json:"size"`
	ModificationDate   time.Time `json:"modification_date"`
}

type MTPService struct {
	app        *application.App
	ctx        context.Context
	mtpdriver  mtp.MTP
	devicePool map[string]mtp.MTPDevice
}

func NewMTPService(app *application.App, mtpdriver mtp.MTP) *MTPService {
	return &MTPService{
		app:        app,
		mtpdriver:  mtpdriver,
		devicePool: make(map[string]mtp.MTPDevice, 0),
	}
}

func (s *MTPService) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	s.ctx = ctx
	return nil
}

func (s *MTPService) GetDevices() ([]DeviceOutput, error) {
	devices, err := s.mtpdriver.GetDevices(s.ctx)
	if err != nil {
		return nil, err
	}

	devicesOutput := make([]DeviceOutput, len(devices))
	for i, device := range devices {
		s.devicePool[device.SerialNumber()] = device
		devicesOutput[i] = DeviceOutput{
			Name:         device.Name(),
			SerialNumber: device.SerialNumber(),
		}
	}

	return devicesOutput, nil
}

func (s *MTPService) GetStorages(deviceSerialNumber string) ([]StorageOutput, error) {
	device, ok := s.devicePool[deviceSerialNumber]
	if !ok {
		return nil, errors.New("no device found")
	}

	storages, err := device.GetStorages(s.ctx)
	if err != nil {
		return nil, err
	}

	storagesOutput := make([]StorageOutput, len(storages))
	for i, storage := range storages {
		storagesOutput[i] = StorageOutput{
			ID:                 storage.ID(),
			DeviceSerialNumber: storage.DeviceSerialNumber(),
			Name:               storage.Name(),
			MaxCapacity:        storage.MaxCapacity(),
			FreeSpace:          storage.FreeSpace(),
		}
	}

	return storagesOutput, nil
}

func (s *MTPService) GetObjects(deviceSerialNumber string, storageID, parentID uint32) ([]ObjectOutput, error) {
	device, ok := s.devicePool[deviceSerialNumber]
	if !ok {
		return nil, errors.New("no device found")
	}

	objects, err := device.GetObjects(s.ctx, storageID, parentID)
	if err != nil {
		return nil, err
	}

	objectsOutput := make([]ObjectOutput, len(objects))
	for i, object := range objects {
		objectsOutput[i] = ObjectOutput{
			ID:                 object.ID(),
			DeviceSerialNumber: object.DeviceSerialNumber(),
			StorageID:          object.StorageID(),
			Name:               object.Name(),
			Format:             object.Format(),
			Size:               object.Size(),
			ModificationDate:   object.ModificationDate(),
		}
	}

	return objectsOutput, nil
}

func (s *MTPService) DeleteObject(deviceSerialNumber string, objectID uint32) error {
	device, ok := s.devicePool[deviceSerialNumber]
	if !ok {
		return errors.New("no device found")
	}

	return device.DeleteObject(s.ctx, objectID)
}

func (s *MTPService) RenameObject(deviceSerialNumber string, objectID uint32, name string) error {
	device, ok := s.devicePool[deviceSerialNumber]
	if !ok {
		return errors.New("no device found")
	}

	return device.RenameObject(s.ctx, objectID, name)
}

func (s *MTPService) PutObjects(deviceSerialNumber string, storageID, parentID uint32, paths []string) error {
	device, ok := s.devicePool[deviceSerialNumber]
	if !ok {
		return errors.New("no device found")
	}

	return device.PutObjects(s.ctx, storageID, parentID, paths)
}
