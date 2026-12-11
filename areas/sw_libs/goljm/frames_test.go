//go:build darwin || linux || windows

package goljm_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm"
)

func TestReadAndWriteSeveralOnDemoDevice(t *testing.T) {
	tests := []struct {
		name  string
		write func(*goljm.Device) error
		read  func(*goljm.Device) ([]float64, error)
		want  int
	}{
		{
			"by name",
			func(d *goljm.Device) error { return d.WriteNames([]string{"DAC0", "DAC1"}, []float64{1, 2}) },
			func(d *goljm.Device) ([]float64, error) {
				return d.ReadNames([]string{"AIN0", "AIN1", "SERIAL_NUMBER"})
			},
			3,
		},
		{
			"by address", // DAC0 and DAC1, then AIN0, AIN1 and SERIAL_NUMBER
			func(d *goljm.Device) error {
				return d.WriteAddresses([]goljm.Register{{Address: 1000, Type: goljm.TypeFloat32}, {Address: 1002, Type: goljm.TypeFloat32}}, []float64{1, 2})
			},
			func(d *goljm.Device) ([]float64, error) {
				return d.ReadAddresses([]goljm.Register{{Address: 0, Type: goljm.TypeFloat32}, {Address: 2, Type: goljm.TypeFloat32}, {Address: 60028, Type: goljm.TypeUint32}})
			},
			3,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device := openDemo(t)
			if err := test.write(device); err != nil {
				t.Fatal(err)
			}
			if values, err := test.read(device); err != nil || len(values) != test.want {
				t.Errorf("read = %v, %v; want %d values", values, err, test.want)
			}
		})
	}
}

func TestNamesToAddresses(t *testing.T) {
	requireLJM(t)
	dac0 := goljm.Register{Address: 1000, Type: goljm.TypeFloat32}
	serialNumber := goljm.Register{Address: 60028, Type: goljm.TypeUint32}
	unknown := goljm.Register{Address: -1, Type: goljm.TypeInvalid}
	tests := []struct {
		name    string
		names   []string
		want    []goljm.Register
		wantErr error
	}{
		{"known names", []string{"DAC0", "SERIAL_NUMBER"}, []goljm.Register{dac0, serialNumber}, nil},
		// Like LJM_NamesToAddresses: the other names are still looked up.
		{"an unknown name", []string{"DAC0", "NOT_A_REGISTER", "SERIAL_NUMBER"}, []goljm.Register{dac0, unknown, serialNumber}, goljm.ErrInvalidName},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registers, err := goljm.NamesToAddresses(test.names)
			if !errors.Is(err, test.wantErr) || !reflect.DeepEqual(registers, test.want) {
				t.Errorf("got %+v, %v; want %+v, %v", registers, err, test.want, test.wantErr)
			}
		})
	}
}

func TestMixedFramesReturnReadsInFrameOrder(t *testing.T) {
	device := openDemo(t)
	results, err := device.Names([]goljm.NameFrame{
		{Name: "DAC0", Write: true, Values: []float64{1.5}, Count: 1},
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
	tests := []struct {
		name string
		call func() error
	}{
		{"ReadNames", func() error { _, err := device.ReadNames([]string{"AIN0", "NOT_A_REGISTER"}); return err }},
		{"WriteNames", func() error { return device.WriteNames([]string{"DAC0", "NOT_A_REGISTER"}, []float64{1, 2}) }},
		{"Names", func() error {
			_, err := device.Names([]goljm.NameFrame{{Name: "NOT_A_REGISTER", Count: 1}})
			return err
		}},
		{"NamesToAddresses", func() error { _, err := goljm.NamesToAddresses([]string{"NOT_A_REGISTER"}); return err }},
	}
	for _, test := range tests {
		if err := test.call(); !errors.Is(err, goljm.ErrInvalidName) {
			t.Errorf("%s: got %v, want %v", test.name, err, goljm.ErrInvalidName)
		}
	}
}

func TestFrameArgumentsAreValidatedBeforeLJM(t *testing.T) {
	float32At := func(address int) goljm.Register { return goljm.Register{Address: address, Type: goljm.TypeFloat32} }
	tests := []struct {
		name string
		call func(*goljm.Device) error
	}{
		{"no registers", func(d *goljm.Device) error { return d.WriteAddresses(nil, nil) }},
		{"fewer values", func(d *goljm.Device) error {
			return d.WriteAddresses([]goljm.Register{float32At(1000), float32At(1002)}, []float64{1})
		}},
		{"address out of range", func(d *goljm.Device) error {
			return d.WriteAddresses([]goljm.Register{float32At(1 << 32)}, []float64{1})
		}},
		{"read of zero values", func(d *goljm.Device) error {
			_, err := d.Addresses([]goljm.Frame{{Register: float32At(0)}})
			return err
		}},
		{"write of no values", func(d *goljm.Device) error {
			_, err := d.Addresses([]goljm.Frame{{Register: float32At(1000), Write: true}})
			return err
		}},
		{"write with a Count that differs from its Values", func(d *goljm.Device) error {
			_, err := d.Addresses([]goljm.Frame{{Register: float32At(1000), Write: true, Values: []float64{1}, Count: 2}})
			return err
		}},
		{"read with Values", func(d *goljm.Device) error {
			_, err := d.Addresses([]goljm.Frame{{Register: float32At(0), Values: []float64{1}, Count: 1}})
			return err
		}},
		{"count past C int", func(d *goljm.Device) error {
			_, err := d.Addresses([]goljm.Frame{{Register: float32At(0), Count: 1 << 31}})
			return err
		}},
		{"no frames", func(d *goljm.Device) error { _, err := d.Addresses(nil); return err }},
		{"no name frames", func(d *goljm.Device) error { _, err := d.Names(nil); return err }},
		{"no names", func(d *goljm.Device) error { _, err := d.ReadNames(nil); return err }},
		{"fewer values by name", func(d *goljm.Device) error { return d.WriteNames([]string{"DAC0"}, nil) }},
		{"read of no registers", func(d *goljm.Device) error { _, err := d.ReadAddresses(nil); return err }},
		{"read address too high", func(d *goljm.Device) error {
			_, err := d.ReadAddresses([]goljm.Register{float32At(70000)})
			return err
		}},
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

func TestFrameErrorMatchesItsError(t *testing.T) {
	var err error = &goljm.FrameError{Err: goljm.ErrMBE2IllegalDataAddress, Address: 1002}
	var frameError *goljm.FrameError
	if !errors.As(err, &frameError) || frameError.Address != 1002 {
		t.Errorf("errors.As(%v) gave %+v, want address 1002", err, frameError)
	}
	if !errors.Is(err, goljm.ErrMBE2IllegalDataAddress) {
		t.Errorf("errors.Is(%v, %v) = false, want true", err, goljm.ErrMBE2IllegalDataAddress)
	}
	if !strings.Contains(err.Error(), "1002") {
		t.Errorf("message %q lacks the register address", err)
	}
}
