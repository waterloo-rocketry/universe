//go:build darwin || linux || windows

package goljm_test

import (
	"encoding/json"
	"errors"
	"math"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm"
)

// The tests list USB only: a network scan takes many seconds.

func TestListAll(t *testing.T) {
	requireLJM(t)
	tests := []struct {
		name string
		list func() ([]goljm.FoundDevice, error)
	}{
		{"ListAll", func() ([]goljm.FoundDevice, error) { return goljm.ListAll(goljm.DeviceT7, goljm.ConnectionUSB) }},
		{"ListAllS", func() ([]goljm.FoundDevice, error) { return goljm.ListAllS("T7", "USB") }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			devices, err := test.list()
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("found %d USB T7s", len(devices)) // a developer may have one attached
			for _, device := range devices {
				if device.DeviceType != goljm.DeviceT7 || device.Registers != nil {
					t.Errorf("found %+v, want a T7 with no register bytes", device)
				}
			}
		})
	}
}

func TestListAllSRejectsNUL(t *testing.T) {
	// Without the check, C would read only "T7" and scan.
	_, err := goljm.ListAllS("T7\x00x", "USB")
	var ljmErr goljm.Error
	if err == nil || errors.As(err, &ljmErr) {
		t.Errorf("got %v, want a validation error", err)
	}
}

func TestListAllSRejectsUnknownType(t *testing.T) {
	requireLJM(t)
	_, err := goljm.ListAllS("NOPE", "USB")
	if !errors.Is(err, goljm.ErrUnparsableDeviceType) {
		t.Errorf("got %v, want %v", err, goljm.ErrUnparsableDeviceType)
	}
}

func TestListAllExtended(t *testing.T) {
	requireLJM(t)
	const serialNumberRegister = 60028 // SERIAL_NUMBER, 2 registers
	// More than LJM_LIST_ALL_SIZE (128): that limit belongs to ListAll, not ListAllExtended.
	devices, err := goljm.ListAllExtended(goljm.DeviceT7, goljm.ConnectionUSB, []goljm.RegisterQuery{{Address: serialNumberRegister, Count: 2}}, 200)
	if err != nil {
		t.Fatal(err)
	}
	for _, device := range devices {
		if len(device.Registers) != 4 {
			t.Errorf("device %d: got %d register bytes, want 4", device.SerialNumber, len(device.Registers))
		}
	}
}

// These fail before LJM is loaded, so they run without it.
func TestListAllExtendedRejectsBadQueries(t *testing.T) {
	tests := []struct {
		name     string
		queries  []goljm.RegisterQuery
		maxFound int
	}{
		{"no queries", nil, 4},
		{"maxFound 0", []goljm.RegisterQuery{{Address: 60028, Count: 2}}, 0},
		{"count 0", []goljm.RegisterQuery{{Address: 0, Count: 2}, {Address: 60028, Count: 0}}, 4},
		{"negative count", []goljm.RegisterQuery{{Address: 0, Count: 2}, {Address: 60028, Count: -4}}, 4},
		{"negative address", []goljm.RegisterQuery{{Address: 0, Count: 2}, {Address: -1, Count: 2}}, 4},
		{"address past 65535", []goljm.RegisterQuery{{Address: 0, Count: 2}, {Address: 70000, Count: 2}}, 4},
		{"count past the address space", []goljm.RegisterQuery{{Address: 0, Count: 2}, {Address: 0, Count: 1 << 20}}, 4},
		{"counts past the address space in all", []goljm.RegisterQuery{{Address: 0, Count: 1 << 16}, {Address: 0, Count: 1}}, 4},
		{"maxFound past a C int", []goljm.RegisterQuery{{Address: 60028, Count: 2}}, math.MaxInt32 + 1},
		{"largest maxFound", []goljm.RegisterQuery{{Address: 60028, Count: 2}}, math.MaxInt},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := goljm.ListAllExtended(goljm.DeviceAny, goljm.ConnectionUSB, test.queries, test.maxFound); err == nil {
				t.Error("got nil error")
			}
		})
	}
}

func TestIPsInfoReportsJSON(t *testing.T) {
	requireLJM(t)
	tests := []struct {
		name string
		read func() (string, error)
	}{
		{"SpecificIPsInfo", goljm.SpecificIPsInfo},
		{"DeepSearchInfo", goljm.DeepSearchInfo},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			report, err := test.read()
			// Without the file, or with a bad one, LJM still writes a report.
			if err != nil && !errors.Is(err, goljm.ErrConfigParsingError) && !errors.Is(err, goljm.ErrConfigFileNotFound) {
				t.Error(err)
			}
			var parsed struct{ ErrorCode *int }
			if jsonErr := json.Unmarshal([]byte(report), &parsed); jsonErr != nil || parsed.ErrorCode == nil {
				t.Errorf("report %q isn't LJM's JSON: %v", report, jsonErr)
			}
		})
	}
}
