//go:build darwin || linux || windows

package goljm_test

import (
	"errors"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm"
)

// openDemo opens LJM's simulated device and closes it when the test ends.
func openDemo(t *testing.T) *goljm.Device {
	t.Helper()
	requireLJM(t)
	device, err := goljm.OpenS(goljm.IdentifierAny, goljm.IdentifierAny, goljm.DemoMode)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = device.Close() })
	return device
}

// openClosedDemo opens LJM's simulated device and closes it.
func openClosedDemo(t *testing.T) *goljm.Device {
	t.Helper()
	device := openDemo(t)
	if err := device.Close(); err != nil {
		t.Fatal(err)
	}
	return device
}

func TestOpenDemoDevice(t *testing.T) {
	requireLJM(t)
	tests := []struct {
		name string
		open func() (*goljm.Device, error)
	}{
		{"OpenS", func() (*goljm.Device, error) {
			return goljm.OpenS(goljm.IdentifierAny, goljm.IdentifierAny, goljm.DemoMode)
		}},
		{"Open", func() (*goljm.Device, error) {
			return goljm.Open(goljm.DeviceAny, goljm.ConnectionAny, goljm.DemoMode)
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, err := test.open()
			if err != nil {
				t.Fatal(err)
			}
			info, err := device.Info()
			if err != nil {
				t.Fatal(err)
			}
			// -2 is LJM's documented demo serial number: a known value shows the outputs aren't swapped.
			if info.SerialNumber != -2 || info.MaxBytesPerMB <= 0 || info.IPAddress.IsValid() {
				t.Errorf("demo device info = %+v, want serial -2, a packet size, and no IP address", info)
			}
			if err := device.Close(); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestOpenRejectsNUL(t *testing.T) {
	// Without the check, C would read only "LJM_DEMO_INSTRUMENT" and open the demo device.
	identifier := goljm.DemoMode + "\x00x"
	tests := []struct {
		name string
		open func() (*goljm.Device, error)
	}{
		{"OpenS", func() (*goljm.Device, error) {
			return goljm.OpenS(goljm.IdentifierAny, goljm.IdentifierAny, identifier)
		}},
		{"Open", func() (*goljm.Device, error) { return goljm.Open(goljm.DeviceAny, goljm.ConnectionAny, identifier) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, err := test.open()
			if err == nil {
				device.Close()
				t.Fatal("opened a device, want an error")
			}
			var ljmErr goljm.Error
			if errors.As(err, &ljmErr) {
				t.Errorf("got LJM error %v, want a validation error", err)
			}
		})
	}
}

func TestClosedDeviceRejectsCalls(t *testing.T) {
	tests := []struct {
		name string
		call func(*goljm.Device) error
	}{
		{"Info", func(d *goljm.Device) error { _, err := d.Info(); return err }},
		{"Close", (*goljm.Device).Close},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(openClosedDemo(t)); !errors.Is(err, goljm.ErrDeviceNotOpen) {
				t.Errorf("got %v, want %v", err, goljm.ErrDeviceNotOpen)
			}
		})
	}
}

// CloseAll closes every device in the process, so this test must not run in parallel with others.
func TestCloseAllClosesDevices(t *testing.T) {
	device := openDemo(t)
	if err := goljm.CloseAll(); err != nil {
		t.Fatal(err)
	}
	if _, err := device.Info(); !errors.Is(err, goljm.ErrDeviceNotOpen) {
		t.Errorf("Info after CloseAll: got %v, want %v", err, goljm.ErrDeviceNotOpen)
	}
	// LJM may give the next device the old handle number; the old Device must not reach it.
	// LJM 1.23.4 numbers demo devices without reuse, so this only fails on an LJM that reuses them.
	openDemo(t)
	if _, err := device.Info(); !errors.Is(err, goljm.ErrDeviceNotOpen) {
		t.Errorf("Info after reopening: got %v, want %v", err, goljm.ErrDeviceNotOpen)
	}
}
