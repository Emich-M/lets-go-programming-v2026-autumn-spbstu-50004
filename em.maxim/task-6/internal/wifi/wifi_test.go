package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	wifiPkg "em.maxim/task-6/internal/wifi"
)

var errWiFiUnavailable = errors.New("wifi unavailable")

func TestService_GetAddresses(t *testing.T) {
	t.Parallel()

	macFirst := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	macSecond := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}

	testCases := []struct {
		name        string
		interfaces  []*wifi.Interface
		mockErr     error
		expected    []net.HardwareAddr
		expectError bool
	}{
		{
			name: "success",
			interfaces: []*wifi.Interface{
				{Name: "wlan0", HardwareAddr: macFirst},
				{Name: "eth0", HardwareAddr: macSecond},
			},
			expected: []net.HardwareAddr{macFirst, macSecond},
		},
		{
			name: "skip nil and empty mac",
			interfaces: []*wifi.Interface{
				nil,
				{Name: "lo", HardwareAddr: nil},
				{Name: "wlan0", HardwareAddr: macFirst},
			},
			expected: []net.HardwareAddr{macFirst},
		},
		{
			name:        "interfaces error",
			mockErr:     errWiFiUnavailable,
			expectError: true,
		},
	}

	for _, testCase := range testCases {
		currentCase := testCase

		t.Run(currentCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)
			mockHandle.On("Interfaces").Return(currentCase.interfaces, currentCase.mockErr).Once()

			service := wifiPkg.New(mockHandle)
			addresses, err := service.GetAddresses()

			if currentCase.expectError {
				require.Error(t, err)
				require.Nil(t, addresses)
			} else {
				require.NoError(t, err)
				require.Equal(t, currentCase.expected, addresses)
			}
		})
	}
}
