//go:build darwin || linux || windows

package goljm_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm"
)

// Registers for the array tests, from the T-series register map.
const (
	userRAM           = "USER_RAM0_U16"
	userRAMAddress    = 46180
	deviceName        = "DEVICE_NAME_DEFAULT"
	deviceNameAddress = 60500
	deviceNameExample = "pad-daq"
)

func TestValueArraysOnDemoDevice(t *testing.T) {
	tests := []struct {
		name  string
		write func(*goljm.Device) error
		read  func(*goljm.Device) ([]float64, error)
	}{
		{
			"by name",
			func(d *goljm.Device) error { return d.WriteNameArray("DAC0", []float64{1, 2}) },
			func(d *goljm.Device) ([]float64, error) { return d.ReadNameArray("AIN0", 3) },
		},
		{
			"by address",
			func(d *goljm.Device) error {
				return d.WriteAddressArray(1000, goljm.TypeFloat32, []float64{1, 2})
			},
			func(d *goljm.Device) ([]float64, error) {
				return d.ReadAddressArray(0, goljm.TypeFloat32, 3)
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device := openDemo(t)
			if err := test.write(device); err != nil {
				t.Fatal(err)
			}
			if values, err := test.read(device); err != nil || len(values) != 3 {
				t.Errorf("read = %v, %v; want 3 values", values, err)
			}
		})
	}
}

func TestByteArraysOnDemoDevice(t *testing.T) {
	// An odd count: LJM pads it to a whole register.
	data := []byte{1, 2, 3}
	tests := []struct {
		name  string
		write func(*goljm.Device) error
		read  func(*goljm.Device) ([]byte, error)
	}{
		{
			"by name",
			func(d *goljm.Device) error { return d.WriteNameByteArray(userRAM, data) },
			func(d *goljm.Device) ([]byte, error) { return d.ReadNameByteArray(userRAM, len(data)) },
		},
		{
			"by address",
			func(d *goljm.Device) error { return d.WriteAddressByteArray(userRAMAddress, data) },
			func(d *goljm.Device) ([]byte, error) { return d.ReadAddressByteArray(userRAMAddress, len(data)) },
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device := openDemo(t)
			if err := test.write(device); err != nil {
				t.Fatal(err)
			}
			// cap too: the padding byte must not show through an append.
			if got, err := test.read(device); err != nil || len(got) != len(data) || cap(got) != len(data) {
				t.Errorf("read = %v (cap %d), %v; want exactly %d bytes", got, cap(got), err, len(data))
			}
		})
	}
}

func TestStringsOnDemoDevice(t *testing.T) {
	tests := []struct {
		name  string
		write func(*goljm.Device) error
		read  func(*goljm.Device) (string, error)
	}{
		{
			"by name",
			func(d *goljm.Device) error { return d.WriteNameString(deviceName, deviceNameExample) },
			func(d *goljm.Device) (string, error) { return d.ReadNameString(deviceName) },
		},
		{
			"by address",
			func(d *goljm.Device) error { return d.WriteAddressString(deviceNameAddress, deviceNameExample) },
			func(d *goljm.Device) (string, error) { return d.ReadAddressString(deviceNameAddress) },
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device := openDemo(t)
			if err := test.write(device); err != nil {
				t.Fatal(err)
			}
			// The demo device doesn't keep the string, so only the call is checked.
			if _, err := test.read(device); err != nil {
				t.Error(err)
			}
		})
	}
}

// LJM 1.23.4 aborts the process for the AIN0 calls, so goljm must catch them first.
func TestNameStringRejectsOtherRegisters(t *testing.T) {
	device := openDemo(t)
	tests := []struct {
		name string
		call func() error
		want error
	}{
		{"ReadNameString of a number", func() error { _, err := device.ReadNameString("AIN0"); return err }, goljm.ErrFunctionDoesNotSupportThisType},
		{"WriteNameString of a number", func() error { return device.WriteNameString("AIN0", "x") }, goljm.ErrFunctionDoesNotSupportThisType},
		{"unknown name", func() error { _, err := device.ReadNameString("NOT_A_REGISTER"); return err }, goljm.ErrInvalidName},
	}
	for _, test := range tests {
		if err := test.call(); !errors.Is(err, test.want) {
			t.Errorf("%s: got %v, want %v", test.name, err, test.want)
		}
	}
}

func TestArrayArgumentsAreValidatedBeforeLJM(t *testing.T) {
	tests := []struct {
		name string
		call func(*goljm.Device) error
	}{
		{"read of zero values", func(d *goljm.Device) error { _, err := d.ReadNameArray("AIN0", 0); return err }},
		{"read of negative values", func(d *goljm.Device) error {
			_, err := d.ReadAddressArray(0, goljm.TypeFloat32, -1)
			return err
		}},
		{"write of no values", func(d *goljm.Device) error { return d.WriteNameArray("DAC0", nil) }},
		{"write of no bytes", func(d *goljm.Device) error { return d.WriteAddressByteArray(userRAMAddress, nil) }},
		{"read of zero bytes", func(d *goljm.Device) error { _, err := d.ReadNameByteArray(userRAM, 0); return err }},
		{"address out of range", func(d *goljm.Device) error { _, err := d.ReadAddressByteArray(-1, 2); return err }},
		{"string too long", func(d *goljm.Device) error {
			return d.WriteAddressString(deviceNameAddress, strings.Repeat("x", 50))
		}},
		{"string with NUL", func(d *goljm.Device) error { return d.WriteNameString(deviceName, "a\x00b") }},
		{"read name with NUL", func(d *goljm.Device) error { _, err := d.ReadNameArray("AIN0\x00x", 1); return err }},
		{"write name with NUL", func(d *goljm.Device) error { return d.WriteNameArray("DAC0\x00x", []float64{1}) }},
		{"byte read name with NUL", func(d *goljm.Device) error { _, err := d.ReadNameByteArray(userRAM+"\x00x", 2); return err }},
		{"byte write name with NUL", func(d *goljm.Device) error { return d.WriteNameByteArray(userRAM+"\x00x", []byte{1, 2}) }},
		{"string address", func(d *goljm.Device) error { _, err := d.ReadAddressString(1 << 32); return err }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Reaching LJM with a closed device would give ErrDeviceNotOpen instead.
			if err := test.call(openClosedDemo(t)); err == nil || errors.Is(err, goljm.ErrDeviceNotOpen) {
				t.Errorf("got %v, want a validation error", err)
			}
		})
	}
}
