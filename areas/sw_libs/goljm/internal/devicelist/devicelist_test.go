package devicelist_test

import (
	"net/netip"
	"reflect"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/devicelist"
)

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
			list := devicelist.New(test.size, 0)
			list.Found = test.found
			if got := len(list.Devices()); got != test.want {
				t.Errorf("found %d with room for %d: got %d devices, want %d", test.found, test.size, got, test.want)
			}
		})
	}
}

func TestDevicesConvertsWhatLJMFilled(t *testing.T) {
	list := devicelist.New(2, 0)
	list.Found = 2
	copy(list.DeviceTypes, []int32{7, 4})
	copy(list.ConnectionTypes, []int32{3, 1})
	copy(list.SerialNumbers, []int32{470010101, 440012345})
	copy(list.IPAddresses, []int32{0x0A000005, 0})
	want := []devicelist.Device{
		{DeviceType: 7, ConnectionType: 3, SerialNumber: 470010101, IPAddress: netip.MustParseAddr("10.0.0.5")},
		{DeviceType: 4, ConnectionType: 1, SerialNumber: 440012345}, // 0 means no IP address
	}
	if got := list.Devices(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDevicesSplitsRegistersPerDevice(t *testing.T) {
	list := devicelist.New(2, 2)
	list.Found = 2
	copy(list.Registers, []byte{1, 2, 3, 4})
	devices := list.Devices()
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
