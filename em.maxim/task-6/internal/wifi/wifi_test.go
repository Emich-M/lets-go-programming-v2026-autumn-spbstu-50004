package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	internalwifi "em.maxim/task-6/internal/wifi"
)

var (
	errWiFi                     = errors.New("wifi error")
	errUnexpectedInterfacesType = errors.New("unexpected interfaces type")
)

type wifiMockHandle struct {
	mock.Mock
}

func (m *wifiMockHandle) Interfaces() ([]*wifi.Interface, error) {
	args := m.Called()

	var ifaces []*wifi.Interface

	raw := args.Get(0)
	if raw != nil {
		typed, ok := raw.([]*wifi.Interface)
		if !ok {
			return nil, fmt.Errorf("%w: %T", errUnexpectedInterfacesType, raw)
		}

		ifaces = typed
	}

	err := args.Error(1)
	if err != nil {
		return ifaces, fmt.Errorf("wifi mock interfaces: %w", err)
	}

	return ifaces, nil
}

func parseMAC(t *testing.T, raw string) net.HardwareAddr {
	t.Helper()

	addr, err := net.ParseMAC(raw)
	require.NoError(t, err)

	return addr
}

func assertWiFiResult[T any](
	t *testing.T,
	m *wifiMockHandle,
	got T,
	err error,
	want T,
	wantErr error,
	wantErrText string,
) {
	t.Helper()

	if wantErr != nil || wantErrText != "" {
		require.Error(t, err)

		if wantErrText != "" {
			require.ErrorContains(t, err, wantErrText)
		}

		if wantErr != nil {
			require.ErrorIs(t, err, wantErr)
		}

		var zero T

		require.Equal(t, zero, got)

		m.AssertExpectations(t)

		return
	}

	require.NoError(t, err)
	require.Equal(t, want, got)

	m.AssertExpectations(t)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	mac1 := parseMAC(t, "00:11:22:33:44:55")
	mac2 := parseMAC(t, "66:77:88:99:aa:bb")

	tests := []struct {
		name        string
		setupMock   func(m *wifiMockHandle)
		want        []net.HardwareAddr
		wantErr     error
		wantErrText string
	}{
		{
			name: "success",
			setupMock: func(m *wifiMockHandle) {
				ifaces := []*wifi.Interface{
					{Name: "wlan0", HardwareAddr: mac1},
					{Name: "wlan1", HardwareAddr: mac2},
				}

				m.On("Interfaces").Return(ifaces, nil).Once()
			},
			want: []net.HardwareAddr{mac1, mac2},
		},
		{
			name: "empty",
			setupMock: func(m *wifiMockHandle) {
				var ifaces []*wifi.Interface

				m.On("Interfaces").Return(ifaces, nil).Once()
			},
			want: []net.HardwareAddr{},
		},
		{
			name: "error",
			setupMock: func(m *wifiMockHandle) {
				var ifaces []*wifi.Interface

				m.On("Interfaces").Return(ifaces, errWiFi).Once()
			},
			wantErr:     errWiFi,
			wantErrText: "getting interfaces",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			m := &wifiMockHandle{}
			tc.setupMock(m)

			got, err := internalwifi.New(m).GetAddresses()

			assertWiFiResult(t, m, got, err, tc.want, tc.wantErr, tc.wantErrText)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		setupMock   func(m *wifiMockHandle)
		want        []string
		wantErr     error
		wantErrText string
	}{
		{
			name: "success",
			setupMock: func(m *wifiMockHandle) {
				ifaces := []*wifi.Interface{
					{Name: "wlan0"},
					{Name: "wlan1"},
				}

				m.On("Interfaces").Return(ifaces, nil).Once()
			},
			want: []string{"wlan0", "wlan1"},
		},
		{
			name: "empty",
			setupMock: func(m *wifiMockHandle) {
				var ifaces []*wifi.Interface

				m.On("Interfaces").Return(ifaces, nil).Once()
			},
			want: []string{},
		},
		{
			name: "error",
			setupMock: func(m *wifiMockHandle) {
				var ifaces []*wifi.Interface

				m.On("Interfaces").Return(ifaces, errWiFi).Once()
			},
			wantErr:     errWiFi,
			wantErrText: "getting interfaces",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			m := &wifiMockHandle{}
			tc.setupMock(m)

			got, err := internalwifi.New(m).GetNames()

			assertWiFiResult(t, m, got, err, tc.want, tc.wantErr, tc.wantErrText)
		})
	}
}
