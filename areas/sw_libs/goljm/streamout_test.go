//go:build darwin || linux || windows

package goljm_test

import (
	"errors"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm"
)

const dac0 = 1000

func TestAperiodicStreamOutOnDemoDevice(t *testing.T) {
	device := openDemo(t)
	if err := device.InitializeAperiodicStreamOut(0, dac0, 1000); err != nil {
		t.Fatal(err)
	}
	room, err := device.WriteAperiodicStreamOut(0, []float64{1, 2, 3})
	if err != nil || room <= 0 {
		t.Errorf("WriteAperiodicStreamOut = %d, %v; want room left in the queue", room, err)
	}
}

func TestPeriodicStreamOutOnDemoDevice(t *testing.T) {
	if err := openDemo(t).PeriodicStreamOut(1, dac0, 1000, []float64{0, 2.5, 5, 2.5}); err != nil {
		t.Fatal(err)
	}
}

func TestStreamOutArgumentsAreValidatedBeforeLJM(t *testing.T) {
	tests := []struct {
		name string
		call func(*goljm.Device) error
	}{
		{"index past a C int", func(d *goljm.Device) error { return d.InitializeAperiodicStreamOut(1<<32, dac0, 1000) }},
		{"bad init target", func(d *goljm.Device) error { return d.InitializeAperiodicStreamOut(0, -1, 1000) }},
		{"index below a C int", func(d *goljm.Device) error { _, err := d.WriteAperiodicStreamOut(-1<<32, []float64{1}); return err }},
		{"no values", func(d *goljm.Device) error { _, err := d.WriteAperiodicStreamOut(0, nil); return err }},
		{"bad target", func(d *goljm.Device) error { return d.PeriodicStreamOut(0, 70000, 1000, []float64{1}) }},
		{"no wave", func(d *goljm.Device) error { return d.PeriodicStreamOut(0, dac0, 1000, nil) }},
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
