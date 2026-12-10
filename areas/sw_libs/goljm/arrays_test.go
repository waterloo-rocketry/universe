//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"strings"
	"testing"
)

func TestValueArraysOnDemoDevice(t *testing.T) {
	device := openDemo(t)
	if err := device.WriteNameArray("DAC0", []float64{1, 2}); err != nil {
		t.Fatal(err)
	}
	if err := device.WriteAddressArray(1000, TypeFloat32, []float64{1, 2}); err != nil {
		t.Fatal(err)
	}
	if values, err := device.ReadNameArray("AIN0", 3); err != nil || len(values) != 3 {
		t.Errorf("ReadNameArray = %v, %v; want 3 values", values, err)
	}
	if values, err := device.ReadAddressArray(0, TypeFloat32, 3); err != nil || len(values) != 3 {
		t.Errorf("ReadAddressArray = %v, %v; want 3 values", values, err)
	}
}

func TestByteArraysOnDemoDevice(t *testing.T) {
	device := openDemo(t)
	// An odd count: LJM pads it to a whole register.
	if err := device.WriteNameByteArray("USER_RAM0_U16", []byte{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	if err := device.WriteAddressByteArray(46180, []byte{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	if data, err := device.ReadNameByteArray("USER_RAM0_U16", 3); err != nil || len(data) != 3 || cap(data) != 3 {
		t.Errorf("ReadNameByteArray = %v, %v; want exactly 3 bytes", data, err)
	}
	if data, err := device.ReadAddressByteArray(46180, 3); err != nil || len(data) != 3 {
		t.Errorf("ReadAddressByteArray = %v, %v; want 3 bytes", data, err)
	}
}

func TestStringsOnDemoDevice(t *testing.T) {
	device := openDemo(t)
	const name = "DEVICE_NAME_DEFAULT"
	if err := device.WriteNameString(name, "pad-daq"); err != nil {
		t.Fatal(err)
	}
	if _, err := device.ReadNameString(name); err != nil {
		t.Fatal(err)
	}
	address, _, err := NameToAddress(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := device.WriteAddressString(address, "pad-daq"); err != nil {
		t.Fatal(err)
	}
	if _, err := device.ReadAddressString(address); err != nil {
		t.Fatal(err)
	}
}

// LJM 1.23.4 aborts the process for these calls, so goljm must catch them first.
func TestNameStringRejectsOtherTypes(t *testing.T) {
	device := openDemo(t)
	if _, err := device.ReadNameString("AIN0"); !errors.Is(err, ErrFunctionDoesNotSupportThisType) {
		t.Errorf("ReadNameString(AIN0): got %v, want %v", err, ErrFunctionDoesNotSupportThisType)
	}
	if err := device.WriteNameString("AIN0", "x"); !errors.Is(err, ErrFunctionDoesNotSupportThisType) {
		t.Errorf("WriteNameString(AIN0): got %v, want %v", err, ErrFunctionDoesNotSupportThisType)
	}
	if _, err := device.ReadNameString("NOT_A_REGISTER"); !errors.Is(err, ErrInvalidName) {
		t.Errorf("unknown name: got %v, want %v", err, ErrInvalidName)
	}
}

func TestArrayArgumentsAreValidatedBeforeLJM(t *testing.T) {
	device := &Device{handle: closedHandle} // reaching LJM would give ErrDeviceNotOpen instead
	checks := map[string]error{
		"read of zero values":     second(device.ReadNameArray("AIN0", 0)),
		"read of negative values": second(device.ReadAddressArray(0, TypeFloat32, -1)),
		"write of no values":      device.WriteNameArray("DAC0", nil),
		"write of no bytes":       device.WriteAddressByteArray(46180, nil),
		"read of zero bytes":      second(device.ReadNameByteArray("USER_RAM0_U16", 0)),
		"address out of range":    second(device.ReadAddressByteArray(-1, 2)),
		"string too long":         device.WriteAddressString(60500, strings.Repeat("x", 50)),
		"string with NUL":         device.WriteNameString("DEVICE_NAME_DEFAULT", "a\x00b"),
		"string address":          second(device.ReadAddressString(1 << 32)),
	}
	for name, err := range checks {
		if err == nil || errors.Is(err, ErrDeviceNotOpen) {
			t.Errorf("%s: got %v, want a validation error", name, err)
		}
	}
}
