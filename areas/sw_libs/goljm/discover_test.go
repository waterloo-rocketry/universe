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

func TestListAllExtendedRejectsEmptyQuery(t *testing.T) {
	if _, err := ListAllExtended(DeviceAny, ConnectionUSB, nil, 4); err == nil {
		t.Error("no queries: got nil error")
	}
	if _, err := ListAllExtended(DeviceAny, ConnectionUSB, []RegisterQuery{{60028, 2}}, 0); err == nil {
		t.Error("maxFound 0: got nil error")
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
