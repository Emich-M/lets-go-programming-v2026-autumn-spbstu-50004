package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	internalwifi "em.maxim/task-6/internal/wifi"
)

type wifiMockHandle struct {
	mock.Mock
}

func (m *wifiMockHandle) Interfaces() ([]*wifi.Interface, error) {
	args := m.Called()

	var ifaces []*wifi.Interface
	if args.Get(0) != nil {
		ifaces = args.Get(0).([]*wifi.Interface)
	}

	return ifaces, args.Error(1)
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
	errBoom := errors.New("wifi error")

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
				m.On("Interfaces").Return([]*wifi.Interface{
					{Name: "wlan0", HardwareAddr: mac1},
					{Name: "wlan1", HardwareAddr: mac2},
				}, nil).Once()
			},
			want: []net.HardwareAddr{mac1, mac2},
		},
		{
			name: "empty",
			setupMock: func(m *wifiMockHandle) {
				m.On("Interfaces").Return([]*wifi.Interface(nil), nil).Once()
			},
			want: []net.HardwareAddr{},
		},
		{
			name: "error",
			setupMock: func(m *wifiMockHandle) {
				m.On("Interfaces").Return(nil, errBoom).Once()
			},
			wantErr:     errBoom,
			wantErrText: "getting interfaces",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			m := &wifiMockHandle{}
			tc.setupMock(m)

			got, err := internalwifi.New(m).GetAddresses()
			if tc.wantErr != nil || tc.wantErrText != "" {
				require.Error(t, err)
				if tc.wantErrText != "" {
					require.ErrorContains(t, err, tc.wantErrText)
				}
				if tc.wantErr != nil {
					require.ErrorIs(t, err, tc.wantErr)
				}
				require.Nil(t, got)
				m.AssertExpectations(t)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
			m.AssertExpectations(t)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	errBoom := errors.New("wifi error")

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
				m.On("Interfaces").Return([]*wifi.Interface{
					{Name: "wlan0"},
					{Name: "wlan1"},
				}, nil).Once()
			},
			want: []string{"wlan0", "wlan1"},
		},
		{
			name: "empty",
			setupMock: func(m *wifiMockHandle) {
				m.On("Interfaces").Return([]*wifi.Interface(nil), nil).Once()
			},
			want: []string{},
		},
		{
			name: "error",
			setupMock: func(m *wifiMockHandle) {
				m.On("Interfaces").Return(nil, errBoom).Once()
			},
			wantErr:     errBoom,
			wantErrText: "getting interfaces",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			m := &wifiMockHandle{}
			tc.setupMock(m)

			got, err := internalwifi.New(m).GetNames()
			if tc.wantErr != nil || tc.wantErrText != "" {
				require.Error(t, err)
				if tc.wantErrText != "" {
					require.ErrorContains(t, err, tc.wantErrText)
				}
				if tc.wantErr != nil {
					require.ErrorIs(t, err, tc.wantErr)
				}
				require.Nil(t, got)
				m.AssertExpectations(t)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
			m.AssertExpectations(t)
		})
	}
}
