package wifi_test

import (
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	myWifi "task-6/internal/wifi"
)

type sentinelError string

func (e sentinelError) Error() string {
	return string(e)
}

const errInterfaces sentinelError = "interfaces error"

type mockIfaceSpec struct {
	name string
	addr string
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	testTable := []struct {
		name        string
		ifaces      []mockIfaceSpec
		expected    []net.HardwareAddr
		errExpected error
	}{
		{
			name: "success with multiple interfaces",
			ifaces: []mockIfaceSpec{
				{name: "eth1", addr: "00:11:22:33:44:55"},
				{name: "eth2", addr: "aa:bb:cc:dd:ee:ff"},
			},
			expected: parseMACs(t, []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"}),
		},
		{
			name:     "success with empty interfaces",
			ifaces:   []mockIfaceSpec{},
			expected: []net.HardwareAddr{},
		},
		{
			name:        "interfaces error",
			errExpected: errInterfaces,
		},
	}

	for _, tc := range testTable {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			wifiService := myWifi.New(mockWifi)

			if tc.errExpected != nil {
				mockWifi.On("Interfaces").Return(nil, tc.errExpected).Once()
			} else {
				mockWifi.On("Interfaces").Return(mockIfaces(t, tc.ifaces), nil).Once()
			}

			actualAddrs, err := wifiService.GetAddresses()

			if tc.errExpected != nil {
				require.ErrorIs(t, err, tc.errExpected)
				require.Nil(t, actualAddrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.expected, actualAddrs)
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	testTable := []struct {
		name        string
		ifaces      []mockIfaceSpec
		expected    []string
		errExpected error
	}{
		{
			name: "success with multiple interfaces",
			ifaces: []mockIfaceSpec{
				{name: "wlan0", addr: "00:11:22:33:44:55"},
				{name: "wlan1", addr: "aa:bb:cc:dd:ee:ff"},
			},
			expected: []string{"wlan0", "wlan1"},
		},
		{
			name:     "success with empty interfaces",
			ifaces:   []mockIfaceSpec{},
			expected: []string{},
		},
		{
			name:        "interfaces error",
			errExpected: errInterfaces,
		},
	}

	for _, tc := range testTable {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			wifiService := myWifi.New(mockWifi)

			if tc.errExpected != nil {
				mockWifi.On("Interfaces").Return(nil, tc.errExpected).Once()
			} else {
				mockWifi.On("Interfaces").Return(mockIfaces(t, tc.ifaces), nil).Once()
			}

			actualNames, err := wifiService.GetNames()

			if tc.errExpected != nil {
				require.ErrorIs(t, err, tc.errExpected)
				require.Nil(t, actualNames)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.expected, actualNames)
		})
	}
}

func mockIfaces(t *testing.T, specs []mockIfaceSpec) []*wifi.Interface {
	t.Helper()

	interfaces := make([]*wifi.Interface, 0, len(specs))

	for i, spec := range specs {
		var hwAddr net.HardwareAddr
		if spec.addr != "" {
			hwAddr = parseMAC(t, spec.addr)
		}

		iface := &wifi.Interface{
			Index:        i + 1,
			Name:         spec.name,
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces
}

func parseMACs(t *testing.T, macStrs []string) []net.HardwareAddr {
	t.Helper()

	addrs := make([]net.HardwareAddr, 0, len(macStrs))
	for _, addr := range macStrs {
		addrs = append(addrs, parseMAC(t, addr))
	}

	return addrs
}

func parseMAC(t *testing.T, macStr string) net.HardwareAddr {
	t.Helper()

	hwAddr, err := net.ParseMAC(macStr)
	require.NoError(t, err)

	return hwAddr
}
