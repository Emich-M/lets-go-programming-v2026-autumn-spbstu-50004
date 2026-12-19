package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	internalwifi "em.maxim/task-6/internal/wifi"
)

var errWiFi = errors.New("wifi error")

type mockWiFiHandle struct {
	interfaces []*wifi.Interface
	err        error
}

func (m *mockWiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	if m.err != nil {
		return nil, m.err
	}

	return m.interfaces, nil
}

func parseMAC(t *testing.T, raw string) net.HardwareAddr {
	t.Helper()

	addr, err := net.ParseMAC(raw)
	require.NoError(t, err)

	return addr
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	mac1 := parseMAC(t, "00:11:22:33:44:55")
	mac2 := parseMAC(t, "66:77:88:99:aa:bb")

	tests := []struct {
		name        string
		handle      internalwifi.WiFiHandle
		want        []net.HardwareAddr
		wantErrText string
	}{
		{
			name: "success",
			handle: &mockWiFiHandle{
				interfaces: []*wifi.Interface{
					{Name: "wlan0", HardwareAddr: mac1},
					{Name: "wlan1", HardwareAddr: mac2},
				},
			},
			want: []net.HardwareAddr{mac1, mac2},
		},
		{
			name:   "empty",
			handle: &mockWiFiHandle{},
			want:   []net.HardwareAddr{},
		},
		{
			name:        "error",
			handle:      &mockWiFiHandle{err: errWiFi},
			wantErrText: "getting interfaces",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := internalwifi.New(tc.handle).GetAddresses()
			if tc.wantErrText != "" {
				require.ErrorContains(t, err, tc.wantErrText)
				require.ErrorIs(t, err, errWiFi)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		handle      internalwifi.WiFiHandle
		want        []string
		wantErrText string
	}{
		{
			name: "success",
			handle: &mockWiFiHandle{
				interfaces: []*wifi.Interface{
					{Name: "wlan0"},
					{Name: "wlan1"},
				},
			},
			want: []string{"wlan0", "wlan1"},
		},
		{
			name:   "empty",
			handle: &mockWiFiHandle{},
			want:   []string{},
		},
		{
			name:        "error",
			handle:      &mockWiFiHandle{err: errWiFi},
			wantErrText: "getting interfaces",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := internalwifi.New(tc.handle).GetNames()
			if tc.wantErrText != "" {
				require.ErrorContains(t, err, tc.wantErrText)
				require.ErrorIs(t, err, errWiFi)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
