//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"testing"
)

const dac0 = 1000

func TestStreamOutOnDemoDevice(t *testing.T) {
	device := openDemo(t)
	if err := device.InitializeAperiodicStreamOut(0, dac0, 1000); err != nil {
		t.Fatal(err)
	}
	room, err := device.WriteAperiodicStreamOut(0, []float64{1, 2, 3})
	if err != nil || room <= 0 {
		t.Errorf("WriteAperiodicStreamOut = %d, %v; want room left in the queue", room, err)
	}
	if err := device.PeriodicStreamOut(1, dac0, 1000, []float64{0, 2.5, 5, 2.5}); err != nil {
		t.Fatal(err)
	}
}

func TestStreamOutArgumentsAreValidatedBeforeLJM(t *testing.T) {
	device := &Device{handle: closedHandle} // reaching LJM would give ErrDeviceNotOpen instead
	checks := map[string]error{
		"index too high":  device.InitializeAperiodicStreamOut(4, dac0, 1000),
		"negative index":  second(device.WriteAperiodicStreamOut(-1, []float64{1})),
		"no values":       second(device.WriteAperiodicStreamOut(0, nil)),
		"bad target":      device.PeriodicStreamOut(0, 70000, 1000, []float64{1}),
		"no wave":         device.PeriodicStreamOut(0, dac0, 1000, nil),
		"bad init target": device.InitializeAperiodicStreamOut(0, -1, 1000),
	}
	for name, err := range checks {
		if err == nil || errors.Is(err, ErrDeviceNotOpen) {
			t.Errorf("%s: got %v, want a validation error", name, err)
		}
	}
}
