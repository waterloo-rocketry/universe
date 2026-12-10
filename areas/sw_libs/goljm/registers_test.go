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
	if value, err := device.ReadAddress(address, dataType); err != nil || value != 0 {
		t.Errorf("ReadAddress(DAC0) = %v, %v; want 0, nil", value, err)
	}
}

func TestOutOfRangeAddressesAreRejected(t *testing.T) {
	device := openDemo(t)
	// 1<<32 + 1000 would wrap to DAC0 (address 1000) in a C int.
	for _, address := range []int{-1, 65536, 1<<32 + 1000} {
		if err := device.WriteAddress(address, TypeFloat32, 5); !errors.Is(err, ErrInvalidAddress) {
			t.Errorf("WriteAddress(%d): got %v, want %v", address, err, ErrInvalidAddress)
		}
		if _, err := device.ReadAddress(address, TypeFloat32); !errors.Is(err, ErrInvalidAddress) {
			t.Errorf("ReadAddress(%d): got %v, want %v", address, err, ErrInvalidAddress)
		}
		if _, err := AddressToType(address); !errors.Is(err, ErrInvalidAddress) {
			t.Errorf("AddressToType(%d): got %v, want %v", address, err, ErrInvalidAddress)
		}
		if _, err := AddressesToTypes([]int{0, address}); !errors.Is(err, ErrInvalidAddress) {
			t.Errorf("AddressesToTypes with %d: got %v, want %v", address, err, ErrInvalidAddress)
		}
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
	if err := device.WriteAddress(1000, TypeFloat32, 1); !errors.Is(err, ErrDeviceNotOpen) {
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
		"AIN0":          {0, TypeFloat32},
		"DAC0":          {1000, TypeFloat32},
		"SERIAL_NUMBER": {60028, TypeUint32},
	} {
		address, dataType, err := NameToAddress(name)
		if err != nil || address != want.address || dataType != want.dataType {
			t.Errorf("NameToAddress(%s) = %d, %d, %v; want %d, %d, nil", name, address, dataType, err, want.address, want.dataType)
		}
	}
}

// 65000 is in the Modbus range but isn't a T-series register.
func TestAddressToType(t *testing.T) {
	requireLJM(t)
	if dataType, err := AddressToType(60028); err != nil || dataType != TypeUint32 {
		t.Errorf("AddressToType(60028) = %d, %v; want TypeUint32, nil", dataType, err)
	}
	if _, err := AddressToType(65000); !errors.Is(err, ErrInvalidAddress) {
		t.Errorf("unknown address: got %v, want %v", err, ErrInvalidAddress)
	}
}

func TestAddressesToTypesMarksUnknownAddresses(t *testing.T) {
	requireLJM(t)
	types, err := AddressesToTypes([]int{0, 65000, 60028})
	if !errors.Is(err, ErrInvalidAddress) {
		t.Errorf("got %v, want %v", err, ErrInvalidAddress)
	}
	if want := []DataType{TypeFloat32, TypeInvalid, TypeUint32}; len(types) != 3 || types[0] != want[0] || types[1] != want[1] || types[2] != want[2] {
		t.Errorf("got types %v, want %v", types, want)
	}
	if _, err := AddressesToTypes(nil); err == nil {
		t.Error("no addresses: got nil error")
	}
}
