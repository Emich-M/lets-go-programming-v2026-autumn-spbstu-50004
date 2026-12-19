package wifi

import (
	"fmt"
	"net"

	"github.com/mdlayher/wifi"
)

type WiFiHandle interface {
	Interfaces() ([]*wifi.Interface, error)
}

type Service struct {
	handle WiFiHandle
}

func New(handle WiFiHandle) Service {
	return Service{
		handle: handle,
	}
}

func (service Service) GetAddresses() ([]net.HardwareAddr, error) {
	interfaces, err := service.handle.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("get interfaces: %w", err)
	}

	addresses := make([]net.HardwareAddr, 0, len(interfaces))

	for _, iface := range interfaces {
		if iface == nil || len(iface.HardwareAddr) == 0 {
			continue
		}

		addresses = append(addresses, iface.HardwareAddr)
	}

	return addresses, nil
}
