//go:build darwin || linux || windows

package goljm

import (
	"encoding/json"
	"errors"
	"testing"
)

// The tests list USB only: a network scan takes many seconds.

func TestListAllUSB(t *testing.T) {
	requireLJM(t)
	devices, err := ListAll(DeviceT7, ConnectionUSB)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("found %d USB T7s", len(devices)) // a developer may have one attached
}

func TestListAllSRejectsUnknownType(t *testing.T) {
	requireLJM(t)
	_, err := ListAllS("NOPE", "USB")
	if !errors.Is(err, ErrUnparsableDeviceType) {
		t.Errorf("got %v, want %v", err, ErrUnparsableDeviceType)
	}
}

func TestListAllExtended(t *testing.T) {
	requireLJM(t)
	const serialNumberRegister = 60028 // SERIAL_NUMBER, 2 registers
	devices, err := ListAllExtended(DeviceT7, ConnectionUSB, []RegisterQuery{{serialNumberRegister, 2}}, 4)
	if err != nil {
		t.Fatal(err)
	}
	for _, device := range devices {
		if len(device.Registers) != 4 {
			t.Errorf("device %d: got %d register bytes, want 4", device.SerialNumber, len(device.Registers))
		}
	}
}

func TestListAllExtendedRejectsBadQueries(t *testing.T) {
	if _, err := ListAllExtended(DeviceAny, ConnectionUSB, nil, 4); err == nil {
		t.Error("no queries: got nil error")
	}
	if _, err := ListAllExtended(DeviceAny, ConnectionUSB, []RegisterQuery{{60028, 2}}, 0); err == nil {
		t.Error("maxFound 0: got nil error")
	}
	for _, query := range []RegisterQuery{{60028, 0}, {60028, -4}, {-1, 2}, {70000, 2}, {0, 1 << 20}} {
		if _, err := ListAllExtended(DeviceAny, ConnectionUSB, []RegisterQuery{{0, 2}, query}, 4); err == nil {
			t.Errorf("query %+v: got nil error", query)
		}
	}
}

func TestDeviceListSplitsRegistersPerDevice(t *testing.T) {
	list := deviceList{
		found:           2,
		deviceTypes:     []int32{7, 7},
		connectionTypes: []int32{1, 1},
		serialNumbers:   []int32{1, 2},
		ipAddresses:     []int32{0, 0},
		registers:       []byte{1, 2, 3, 4},
		bytesPerDevice:  2,
	}
	devices, err := list.devices(0)
	if err != nil {
		t.Fatal(err)
	}
	if string(devices[0].Registers) != "\x01\x02" || string(devices[1].Registers) != "\x03\x04" {
		t.Fatalf("got registers %v and %v, want [1 2] and [3 4]", devices[0].Registers, devices[1].Registers)
	}
	_ = append(devices[0].Registers, 9)
	if devices[1].Registers[0] != 3 {
		t.Error("appending to one device's registers changed the next device's")
	}
}

func TestDeviceListBoundsLJMCount(t *testing.T) {
	list := deviceList{found: 5}
	list.allocate(2)
	if devices, _ := list.devices(0); len(devices) != 2 {
		t.Errorf("found 5 with room for 2: got %d devices, want 2", len(devices))
	}
	list.found = -1
	if devices, _ := list.devices(0); len(devices) != 0 {
		t.Errorf("found -1: got %d devices, want 0", len(devices))
	}
}

func TestDeviceListKeepsDevicesOnWarning(t *testing.T) {
	list := deviceList{found: 1}
	list.allocate(1)
	devices, err := list.devices(int32(ErrFramesOmittedDueToPacketSize))
	if len(devices) != 1 || !errors.Is(err, ErrFramesOmittedDueToPacketSize) {
		t.Errorf("got %d devices and %v, want 1 device and the warning", len(devices), err)
	}
}

func TestDeviceListConvertsFoundDevices(t *testing.T) {
	list := deviceList{
		found:           1,
		deviceTypes:     []int32{7, 0},
		connectionTypes: []int32{3, 0},
		serialNumbers:   []int32{470010101, 0},
		ipAddresses:     []int32{0x0A000005, 0},
	}
	devices, err := list.devices(0)
	if err != nil {
		t.Fatal(err)
	}
	want := FoundDevice{DeviceType: DeviceT7, ConnectionType: ConnectionEthernet, SerialNumber: 470010101, IPAddress: ipFromNumber(0x0A000005)}
	if len(devices) != 1 || devices[0].DeviceType != want.DeviceType || devices[0].IPAddress.String() != "10.0.0.5" || devices[0].SerialNumber != want.SerialNumber {
		t.Errorf("got %+v, want only %+v", devices, want)
	}
	if _, err := list.devices(1227); !errors.Is(err, ErrDeviceNotFound) {
		t.Errorf("error code: got %v, want %v", err, ErrDeviceNotFound)
	}
}

func TestIPsInfoReportsJSON(t *testing.T) {
	requireLJM(t)
	for name, read := range map[string]func() (string, error){
		"SpecificIPsInfo": SpecificIPsInfo,
		"DeepSearchInfo":  DeepSearchInfo,
	} {
		report, err := read()
		if err != nil && !errors.Is(err, ErrConfigParsingError) && !errors.Is(err, ErrConfigFileNotFound) {
			t.Errorf("%s: %v", name, err)
		}
		var parsed struct{ ErrorCode *int }
		if jsonErr := json.Unmarshal([]byte(report), &parsed); jsonErr != nil || parsed.ErrorCode == nil {
			t.Errorf("%s: report %q isn't LJM's JSON: %v", name, report, jsonErr)
		}
	}
}
