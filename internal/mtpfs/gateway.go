package mtpfs

import (
	"AndroidTransfer/internal/mtp"
	"errors"

	lib "github.com/ganeshrvel/go-mtpfs/mtp"
	"github.com/ganeshrvel/usb"
)

type Gateway struct {
	discovered []mtp.Session
	usbCtx     *usb.Context
}

func NewGateway(usbCtx *usb.Context) *Gateway {
	return &Gateway{
		usbCtx: usbCtx,
	}
}

func (g *Gateway) devices() []mtp.Device {
	devices := []mtp.Device{}
	if len(g.discovered) > 0 {
		for _, d := range g.discovered {
			devices = append(devices, d.Device())
		}
	}

	return devices
}

func (g *Gateway) List() ([]mtp.Device, error) {
	if len(g.discovered) > 0 {
		return g.devices(), nil
	}

	foundDevices, err := lib.FindDevices(g.usbCtx)
	if err != nil {
		return nil, err
	}

	discovered := []mtp.Session{}
	for _, fd := range foundDevices {
		sess, err := NewSession(fd)
		if err != nil {
			return nil, err
		}

		discovered = append(discovered, sess)
	}

	g.discovered = discovered
	return g.devices(), nil
}

func (g *Gateway) Select(d mtp.Device, storageID uint32) (mtp.Session, error) {
	if len(g.discovered) > 0 {
		for _, disc := range g.discovered {
			if disc.Device().SerialNumber == d.SerialNumber {
				disc.SelectStorage(storageID)
				return disc, nil
			}
		}
	}

	return nil, errors.New("no device/storage found")
}

func (g *Gateway) Release() {
	if len(g.discovered) > 0 {
		for _, session := range g.discovered {
			session.Close()
		}
	}
}
