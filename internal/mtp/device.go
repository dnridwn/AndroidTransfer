package mtp

type Device struct {
	SerialNumber string    `json:"serial_number"`
	Name         string    `json:"name"`
	Storages     []Storage `json:"storages"`
}
