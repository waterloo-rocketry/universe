//go:build darwin || linux || windows

package goljm_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm"
)

func TestReadAndWriteOnDemoDevice(t *testing.T) {
	// The demo device accepts writes and reads every register as 0.
	tests := []struct {
		name  string
		write func(*goljm.Device) error
		read  func(*goljm.Device) (float64, error)
	}{
		{
			"by name",
			func(d *goljm.Device) error { return d.WriteName("DAC0", 1.5) },
			func(d *goljm.Device) (float64, error) { return d.ReadName("AIN0") },
		},
		{
			"by address", // DAC0 and AIN0
			func(d *goljm.Device) error { return d.WriteAddress(1000, goljm.TypeFloat32, 1.5) },
			func(d *goljm.Device) (float64, error) { return d.ReadAddress(0, goljm.TypeFloat32) },
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device := openDemo(t)
			if err := test.write(device); err != nil {
				t.Fatal(err)
			}
			if value, err := test.read(device); err != nil || value != 0 {
				t.Errorf("read = %v, %v; want 0, nil", value, err)
			}
		})
	}
}

// registerCalls reads or writes one register at address, so a test can check how each rejects it.
var registerCalls = []struct {
	name string
	call func(d *goljm.Device, address int) error
}{
	{"WriteAddress", func(d *goljm.Device, address int) error { return d.WriteAddress(address, goljm.TypeFloat32, 5) }},
	{"ReadAddress", func(d *goljm.Device, address int) error {
		_, err := d.ReadAddress(address, goljm.TypeFloat32)
		return err
	}},
	{"AddressToType", func(_ *goljm.Device, address int) error { _, err := goljm.AddressToType(address); return err }},
	{"AddressesToTypes", func(_ *goljm.Device, address int) error {
		_, err := goljm.AddressesToTypes([]int{0, address})
		return err
	}},
}

func TestOutOfRangeAddressesAreRejected(t *testing.T) {
	device := openDemo(t)
	addresses := []int{
		-1,
		65536,
		1<<32 + 1000, // would wrap to DAC0 (address 1000) in a C int
	}
	for _, call := range registerCalls {
		for _, address := range addresses {
			if err := call.call(device, address); !errors.Is(err, goljm.ErrInvalidAddress) {
				t.Errorf("%s(%d): got %v, want %v", call.name, address, err, goljm.ErrInvalidAddress)
			}
		}
	}
}

func TestUnknownRegisterName(t *testing.T) {
	device := openDemo(t)
	tests := []struct {
		name string
		call func() error
	}{
		{"ReadName", func() error { _, err := device.ReadName("NOT_A_REGISTER"); return err }},
		{"WriteName", func() error { return device.WriteName("NOT_A_REGISTER", 1) }},
		{"NameToAddress", func() error { _, _, err := goljm.NameToAddress("NOT_A_REGISTER"); return err }},
	}
	for _, test := range tests {
		if err := test.call(); !errors.Is(err, goljm.ErrInvalidName) {
			t.Errorf("%s: got %v, want %v", test.name, err, goljm.ErrInvalidName)
		}
	}
}

func TestRegisterNameWithNULIsRejectedBeforeLJM(t *testing.T) {
	// Without the check, C would read only "DAC0" and write that register.
	const name = "DAC0\x00_OFFSET"
	tests := []struct {
		name string
		call func(*goljm.Device) error
	}{
		{"ReadName", func(d *goljm.Device) error { _, err := d.ReadName(name); return err }},
		{"WriteName", func(d *goljm.Device) error { return d.WriteName(name, 5) }},
		{"NameToAddress", func(*goljm.Device) error { _, _, err := goljm.NameToAddress(name); return err }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Reaching LJM with a closed device would give ErrDeviceNotOpen instead.
			var ljmErr goljm.Error
			if err := test.call(openClosedDemo(t)); err == nil || errors.As(err, &ljmErr) {
				t.Errorf("got %v, want a validation error", err)
			}
		})
	}
}

func TestClosedDeviceRejectsReadsAndWrites(t *testing.T) {
	tests := []struct {
		name string
		call func(*goljm.Device) error
	}{
		{"ReadName", func(d *goljm.Device) error { _, err := d.ReadName("AIN0"); return err }},
		{"WriteName", func(d *goljm.Device) error { return d.WriteName("DAC0", 1) }},
		{"ReadAddress", func(d *goljm.Device) error { _, err := d.ReadAddress(0, goljm.TypeFloat32); return err }},
		{"WriteAddress", func(d *goljm.Device) error { return d.WriteAddress(1000, goljm.TypeFloat32, 1) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(openClosedDemo(t)); !errors.Is(err, goljm.ErrDeviceNotOpen) {
				t.Errorf("got %v, want %v", err, goljm.ErrDeviceNotOpen)
			}
		})
	}
}

// Addresses and types from the T-series register map.
func TestNameToAddress(t *testing.T) {
	requireLJM(t)
	tests := []struct {
		name     string
		address  int
		dataType goljm.DataType
	}{
		{"AIN0", 0, goljm.TypeFloat32},
		{"DAC0", 1000, goljm.TypeFloat32},
		{"SERIAL_NUMBER", 60028, goljm.TypeUint32},
	}
	for _, test := range tests {
		address, dataType, err := goljm.NameToAddress(test.name)
		if err != nil || address != test.address || dataType != test.dataType {
			t.Errorf("NameToAddress(%s) = %d, %d, %v; want %d, %d, nil", test.name, address, dataType, err, test.address, test.dataType)
		}
	}
}

func TestAddressToType(t *testing.T) {
	requireLJM(t)
	tests := []struct {
		address int
		want    goljm.DataType
		wantErr error
	}{
		{0, goljm.TypeFloat32, nil},
		{60028, goljm.TypeUint32, nil},
		{65000, goljm.TypeInvalid, goljm.ErrInvalidAddress}, // in the Modbus range, but not a T-series register
	}
	for _, test := range tests {
		got, err := goljm.AddressToType(test.address)
		if !errors.Is(err, test.wantErr) || (err == nil && got != test.want) {
			t.Errorf("AddressToType(%d) = %d, %v; want %d, %v", test.address, got, err, test.want, test.wantErr)
		}
	}
}

func TestAddressesToTypesMarksUnknownAddresses(t *testing.T) {
	requireLJM(t)
	types, err := goljm.AddressesToTypes([]int{0, 65000, 60028})
	if !errors.Is(err, goljm.ErrInvalidAddress) {
		t.Errorf("got %v, want %v", err, goljm.ErrInvalidAddress)
	}
	if want := []goljm.DataType{goljm.TypeFloat32, goljm.TypeInvalid, goljm.TypeUint32}; !reflect.DeepEqual(types, want) {
		t.Errorf("got types %v, want %v", types, want)
	}
	if _, err := goljm.AddressesToTypes(nil); err == nil {
		t.Error("no addresses: got nil error")
	}
}
