//go:build darwin || linux || windows

package goljm

import (
	"net/netip"
	"os"
	"reflect"
	"testing"
)

// This test replaces LJM_CleanInfo with a fake, to see which handle readInfo frees.
// It is an internal test because that call is a package variable.
func TestReadInfoCleansTheHandleWithoutAnInfoPointer(t *testing.T) {
	if err := Load(); err != nil {
		if os.Getenv("GOLJM_REQUIRE_LJM") == "1" {
			t.Fatal(err)
		}
		t.Skip("LJM not installed:", err)
	}
	saved := ljmCleanInfo
	t.Cleanup(func() { ljmCleanInfo = saved })
	var cleaned int32
	ljmCleanInfo = func(infoHandle int32) int32 {
		cleaned = infoHandle
		return 0
	}

	// LJM gave out a handle for the report but left the pointer to it nil.
	report, err := readInfo(func(infoHandle *int32, _ **byte) int32 {
		*infoHandle = 7
		return 0
	})

	if report != "" || err != nil {
		t.Errorf("readInfo = %q, %v; want %q, nil", report, err, "")
	}
	if cleaned != 7 {
		t.Errorf("CleanInfo got handle %d, want 7: the handle owns the report, so LJM keeps it", cleaned)
	}
}

func TestDevicesBoundsLJMCount(t *testing.T) {
	tests := []struct {
		name  string
		found int32
		size  int
		want  int
	}{
		{"none found", 0, 2, 0},
		{"fewer than room", 1, 2, 1},
		{"as many as room", 2, 2, 2},
		{"more than room", 5, 2, 2},
		{"negative", -1, 2, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			list := newDeviceList(test.size, 0)
			list.found = test.found
			if got := len(list.devices()); got != test.want {
				t.Errorf("found %d with room for %d: got %d devices, want %d", test.found, test.size, got, test.want)
			}
		})
	}
}

func TestDevicesConvertsWhatLJMFilled(t *testing.T) {
	list := newDeviceList(2, 0)
	list.found = 2
	copy(list.deviceTypes, []int32{7, 4})
	copy(list.connectionTypes, []int32{3, 1})
	copy(list.serialNumbers, []int32{470010101, 440012345})
	copy(list.ipAddresses, []int32{0x0A000005, 0})
	want := []FoundDevice{
		{DeviceType: 7, ConnectionType: 3, SerialNumber: 470010101, IPAddress: netip.MustParseAddr("10.0.0.5")},
		{DeviceType: 4, ConnectionType: 1, SerialNumber: 440012345}, // 0 means no IP address
	}
	if got := list.devices(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDevicesSplitsRegistersPerDevice(t *testing.T) {
	list := newDeviceList(2, 2)
	list.found = 2
	copy(list.registers, []byte{1, 2, 3, 4})
	devices := list.devices()
	tests := []struct {
		device int
		want   []byte
	}{
		{0, []byte{1, 2}},
		{1, []byte{3, 4}},
	}
	for _, test := range tests {
		if got := devices[test.device].Registers; !reflect.DeepEqual(got, test.want) {
			t.Errorf("device %d registers = %v, want %v", test.device, got, test.want)
		}
	}
	_ = append(devices[0].Registers, 9)
	if devices[1].Registers[0] != 3 {
		t.Error("appending to one device's registers changed the next device's")
	}
}
