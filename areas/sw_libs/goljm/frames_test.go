//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"testing"
)

func TestReadAndWriteSeveralNamesOnDemoDevice(t *testing.T) {
	device := openDemo(t)
	if err := device.WriteNames([]string{"DAC0", "DAC1"}, []float64{1, 2}); err != nil {
		t.Fatal(err)
	}
	values, err := device.ReadNames([]string{"AIN0", "AIN1", "SERIAL_NUMBER"})
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 3 {
		t.Errorf("got %d values, want 3", len(values))
	}
}

func TestReadAndWriteSeveralAddressesOnDemoDevice(t *testing.T) {
	device := openDemo(t)
	registers, err := NamesToAddresses([]string{"DAC0", "DAC1"})
	if err != nil {
		t.Fatal(err)
	}
	if want := (Register{1002, TypeFloat32}); registers[1] != want {
		t.Errorf("DAC1 = %+v, want %+v", registers[1], want)
	}
	if err := device.WriteAddresses(registers, []float64{1, 2}); err != nil {
		t.Fatal(err)
	}
	if values, err := device.ReadAddresses(registers); err != nil || len(values) != 2 {
		t.Errorf("ReadAddresses = %v, %v; want 2 values", values, err)
	}
}

func TestMixedFramesReturnReadsInFrameOrder(t *testing.T) {
	device := openDemo(t)
	results, err := device.Names([]NameFrame{
		{Name: "DAC0", Write: true, Values: []float64{1.5}},
		{Name: "AIN0", Count: 3},
		{Name: "SERIAL_NUMBER", Count: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 3 || results[0] != nil || len(results[1]) != 3 || len(results[2]) != 1 {
		t.Errorf("got %v, want nil for the write, then 3 values and 1 value", results)
	}
}

func TestUnknownNameIsReportedBeforeAnyIO(t *testing.T) {
	device := openDemo(t)
	_, err := device.ReadNames([]string{"AIN0", "NOT_A_REGISTER"})
	if !errors.Is(err, ErrInvalidName) {
		t.Errorf("ReadNames: got %v, want %v", err, ErrInvalidName)
	}
	_, err = device.Names([]NameFrame{{Name: "NOT_A_REGISTER", Count: 1}})
	if !errors.Is(err, ErrInvalidName) {
		t.Errorf("Names: got %v, want %v", err, ErrInvalidName)
	}
}

func TestFrameArgumentsAreValidatedBeforeLJM(t *testing.T) {
	device := &Device{handle: closedHandle} // reaching LJM would give ErrDeviceNotOpen instead
	checks := map[string]error{
		"no registers":          device.WriteAddresses(nil, nil),
		"fewer values":          device.WriteAddresses([]Register{{1000, TypeFloat32}, {1002, TypeFloat32}}, []float64{1}),
		"address out of range":  device.WriteAddresses([]Register{{1 << 32, TypeFloat32}}, []float64{1}),
		"read of zero values":   second(device.Addresses([]Frame{{Register: Register{0, TypeFloat32}}})),
		"write of no values":    second(device.Addresses([]Frame{{Register: Register{1000, TypeFloat32}, Write: true}})),
		"no frames":             second(device.Addresses(nil)),
		"no name frames":        second(device.Names(nil)),
		"no names":              second(device.ReadNames(nil)),
		"fewer values by name":  device.WriteNames([]string{"DAC0"}, nil),
		"count past C int":      second(device.Addresses([]Frame{{Register: Register{0, TypeFloat32}, Count: 1 << 31}})),
		"read of no registers":  second(device.ReadAddresses(nil)),
		"read address too high": second(device.ReadAddresses([]Register{{70000, TypeFloat32}})),
	}
	for name, err := range checks {
		if err == nil || errors.Is(err, ErrDeviceNotOpen) {
			t.Errorf("%s: got %v, want a validation error", name, err)
		}
	}
}

func second[T any](_ T, err error) error { return err }

func TestCheckFramesReportsTheRegister(t *testing.T) {
	err := checkFrames(int32(ErrMBE2IllegalDataAddress), 1002)
	var frameError *FrameError
	if !errors.As(err, &frameError) || frameError.Address != 1002 || !errors.Is(err, ErrMBE2IllegalDataAddress) {
		t.Errorf("got %v, want a FrameError for address 1002 matching %v", err, ErrMBE2IllegalDataAddress)
	}
	if err := checkFrames(int32(ErrDeviceNotOpen), noErrorAddress); !errors.Is(err, ErrDeviceNotOpen) || errors.As(err, &frameError) {
		t.Errorf("no error address: got %#v, want a plain Error", err)
	}
	if err := checkFrames(0, 1002); err != nil {
		t.Errorf("success: got %v, want nil", err)
	}
}
