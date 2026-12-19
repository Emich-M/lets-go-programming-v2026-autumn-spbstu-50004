package wifi_test

import (
	"fmt"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

type WiFiHandle struct {
	mock.Mock
}

func NewWiFiHandle(t *testing.T) *WiFiHandle {
	t.Helper()

	handle := &WiFiHandle{}
	handle.Test(t)

	t.Cleanup(func() {
		handle.AssertExpectations(t)
	})

	return handle
}

func (m *WiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	args := m.Called()

	var interfaces []*wifi.Interface
	if first := args.Get(0); first != nil {
		interfaces, _ = first.([]*wifi.Interface)
	}

	err := args.Error(1)
	if err != nil {
		return interfaces, fmt.Errorf("wifi mock interfaces: %w", err)
	}

	return interfaces, nil
}
