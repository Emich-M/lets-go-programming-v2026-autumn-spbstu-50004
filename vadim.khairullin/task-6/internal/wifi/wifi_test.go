package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/BinaryKenny/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errTest = errors.New("getting interfaces")

type testCase struct {
	interfaces  []string
	errExpected error
	wantError   bool
}

func AddressCases() []testCase {
	return []testCase{
		{
			interfaces:  []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
			errExpected: nil,
			wantError:   false,
		},
		{
			interfaces:  nil,
			errExpected: errTest,
			wantError:   true,
		},
		{
			interfaces:  nil,
			errExpected: nil,
			wantError:   false,
		},
	}
}

func NameCases() []testCase {
	return []testCase{
		{
			interfaces:  nil,
			errExpected: errTest,
			wantError:   true,
		},
		{
			interfaces:  []string{"eth0", "en0"},
			errExpected: nil,
			wantError:   false,
		},
		{
			interfaces:  nil,
			errExpected: nil,
			wantError:   false,
		},
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, test := range NameCases() {
		mockInterfaces := mockIfacesNames(test.interfaces)
		mockHandle := NewMockWiFiHandle(t)
		mockHandle.EXPECT().Interfaces().Return(mockInterfaces, test.errExpected)

		service := wifi.New(mockHandle)
		names, err := service.GetNames()

		if test.wantError {
			require.ErrorContains(t, err, test.errExpected.Error())
			require.Nil(t, names)
		} else {
			require.NoError(t, err)

			expected := test.interfaces
			if expected == nil {
				expected = []string{}
			}

			require.Equal(t, expected, names)
		}
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, test := range AddressCases() {
		mockInterfaces := mockIfacesAddrs(test.interfaces)
		mockHandle := NewMockWiFiHandle(t)
		mockHandle.EXPECT().Interfaces().Return(mockInterfaces, test.errExpected)

		service := wifi.New(mockHandle)
		addrs, err := service.GetAddresses()

		if test.wantError {
			require.ErrorContains(t, err, test.errExpected.Error())
			require.Nil(t, addrs)
		} else {
			require.NoError(t, err)

			expected := make([]net.HardwareAddr, 0, len(test.interfaces))
			for _, iface := range mockInterfaces {
				expected = append(expected, iface.HardwareAddr)
			}

			require.Equal(t, expected, addrs)
		}
	}
}

func mockIfacesAddrs(addrs []string) []*mdwifi.Interface {
	interfaces := make([]*mdwifi.Interface, 0, len(addrs))

	for i, addrStr := range addrs {
		hwAddr, err := net.ParseMAC(addrStr)
		if err != nil {
			continue
		}

		iface := &mdwifi.Interface{
			Index:        i + 1,
			Name:         "eth0",
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         mdwifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		}

		interfaces = append(interfaces, iface)
	}

	return interfaces
}

func mockIfacesNames(names []string) []*mdwifi.Interface {
	interfaces := make([]*mdwifi.Interface, 0, len(names))

	for i, name := range names {
		iface := &mdwifi.Interface{
			Index:        i + 1,
			Name:         name,
			HardwareAddr: nil,
			PHY:          1,
			Device:       1,
			Type:         mdwifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		}

		interfaces = append(interfaces, iface)
	}

	return interfaces
}
