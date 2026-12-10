//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"testing"
)

func TestReadAndWriteByNameOnDemoDevice(t *testing.T) {
	device := openDemo(t)
	if err := device.WriteName("DAC0", 1.5); err != nil {
		t.Fatal(err)
	}
	// The demo device accepts writes and reads every register as 0.
	if value, err := device.ReadName("AIN0"); err != nil || value != 0 {
		t.Errorf("ReadName(AIN0) = %v, %v; want 0, nil", value, err)
	}
}

func TestReadAndWriteByAddressOnDemoDevice(t *testing.T) {
	device := openDemo(t)
	address, dataType, err := NameToAddress("DAC0")
	if err != nil {
		t.Fatal(err)
	}
	if err := device.WriteAddress(address, dataType, 1.5); err != nil {
		t.Fatal(err)
	}
	if _, err := device.ReadAddress(address, dataType); err != nil {
		t.Fatal(err)
	}
}

func TestUnknownRegisterName(t *testing.T) {
	device := openDemo(t)
	if _, err := device.ReadName("NOT_A_REGISTER"); !errors.Is(err, ErrInvalidName) {
		t.Errorf("ReadName: got %v, want %v", err, ErrInvalidName)
	}
	if err := device.WriteName("NOT_A_REGISTER", 1); !errors.Is(err, ErrInvalidName) {
		t.Errorf("WriteName: got %v, want %v", err, ErrInvalidName)
	}
	if _, _, err := NameToAddress("NOT_A_REGISTER"); !errors.Is(err, ErrInvalidName) {
		t.Errorf("NameToAddress: got %v, want %v", err, ErrInvalidName)
	}
}

func TestClosedDeviceRejectsReadsAndWrites(t *testing.T) {
	device := openDemo(t)
	if err := device.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := device.ReadName("AIN0"); !errors.Is(err, ErrDeviceNotOpen) {
		t.Errorf("ReadName: got %v, want %v", err, ErrDeviceNotOpen)
	}
	if err := device.WriteAddress(1000, Float32, 1); !errors.Is(err, ErrDeviceNotOpen) {
		t.Errorf("WriteAddress: got %v, want %v", err, ErrDeviceNotOpen)
	}
}

// Addresses and types from the T-series register map.
func TestNameToAddress(t *testing.T) {
	requireLJM(t)
	for name, want := range map[string]struct {
		address  int
		dataType DataType
	}{
		"AIN0":          {0, Float32},
		"DAC0":          {1000, Float32},
		"SERIAL_NUMBER": {60028, Uint32},
	} {
		address, dataType, err := NameToAddress(name)
		if err != nil || address != want.address || dataType != want.dataType {
			t.Errorf("NameToAddress(%s) = %d, %d, %v; want %d, %d, nil", name, address, dataType, err, want.address, want.dataType)
		}
	}
}

func TestAddressToType(t *testing.T) {
	requireLJM(t)
	if dataType, err := AddressToType(60028); err != nil || dataType != Uint32 {
		t.Errorf("AddressToType(60028) = %d, %v; want Uint32, nil", dataType, err)
	}
	if _, err := AddressToType(123456); !errors.Is(err, ErrInvalidAddress) {
		t.Errorf("unknown address: got %v, want %v", err, ErrInvalidAddress)
	}
}

func TestAddressesToTypesMarksUnknownAddresses(t *testing.T) {
	requireLJM(t)
	types, err := AddressesToTypes([]int{0, 123456, 60028})
	if !errors.Is(err, ErrInvalidAddress) {
		t.Errorf("got %v, want %v", err, ErrInvalidAddress)
	}
	if want := []DataType{Float32, -1, Uint32}; len(types) != 3 || types[0] != want[0] || types[1] != want[1] || types[2] != want[2] {
		t.Errorf("got types %v, want %v", types, want)
	}
	if _, err := AddressesToTypes(nil); err == nil {
		t.Error("no addresses: got nil error")
	}
}
