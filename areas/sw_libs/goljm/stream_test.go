//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"os"
	"testing"
)

// LJM's demo device can't stream, so without hardware these tests cover the error paths.

func TestDemoDeviceCannotStream(t *testing.T) {
	device := openDemo(t)
	if _, err := device.StartStream([]int{0, 2}, 25, 1000); !errors.Is(err, ErrCouldNotStartStream) {
		t.Errorf("StartStream: got %v, want %v", err, ErrCouldNotStartStream)
	}
	if _, _, err := device.StreamBurst([]int{0, 2}, 100, 10); !errors.Is(err, ErrCouldNotStartStream) {
		t.Errorf("StreamBurst: got %v, want %v", err, ErrCouldNotStartStream)
	}
	if _, _, err := device.StreamTCPReceiveBuffer(); !errors.Is(err, ErrStreamNotInitialized) {
		t.Errorf("StreamTCPReceiveBuffer: got %v, want %v", err, ErrStreamNotInitialized)
	}
}

func TestStreamArgumentsAreValidatedBeforeLJM(t *testing.T) {
	device := &Device{handle: closedHandle} // reaching LJM would give ErrDeviceNotOpen instead
	checks := map[string]error{
		"empty scan list":       second(device.StartStream(nil, 25, 1000)),
		"zero scans per read":   second(device.StartStream([]int{0}, 0, 1000)),
		"read past a C int":     second(device.StartStream([]int{0, 2}, 1<<30, 1000)),
		"address out of range":  second(device.StartStream([]int{0, 70000}, 25, 1000)),
		"burst of zero scans":   third(device.StreamBurst([]int{0}, 100, 0)),
		"burst with no address": third(device.StreamBurst(nil, 100, 10)),
	}
	for name, err := range checks {
		if err == nil || errors.Is(err, ErrDeviceNotOpen) {
			t.Errorf("%s: got %v, want a validation error", name, err)
		}
	}
}

func third[T, U any](_ T, _ U, err error) error { return err }

func TestReadStreamWithoutStream(t *testing.T) {
	device := openDemo(t)
	if _, err := device.ReadStream(); !errors.Is(err, ErrStreamNotInitialized) {
		t.Errorf("ReadStream: got %v, want %v", err, ErrStreamNotInitialized)
	}
	if err := device.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := device.ReadStream(); !errors.Is(err, ErrStreamNotInitialized) {
		t.Errorf("ReadStream after Close: got %v, want %v", err, ErrStreamNotInitialized)
	}
}

// TestStreamOnT7 streams from a real T7 over USB. Set GOLJM_T7=1 to run it.
func TestStreamOnT7(t *testing.T) {
	if os.Getenv("GOLJM_T7") != "1" {
		t.Skip("set GOLJM_T7=1 with a T7 on USB")
	}
	requireLJM(t)
	device, err := OpenS("T7", "USB", IdentifierAny)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	const scansPerRead = 25
	rate, err := device.StartStream([]int{0, 2}, scansPerRead, 1000) // AIN0 and AIN1
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("device runs at %v Hz", rate)
	for range 20 {
		batch, err := device.ReadStream()
		if err != nil {
			t.Fatal(err)
		}
		if len(batch.Values) != 2*scansPerRead {
			t.Fatalf("got %d values, want %d", len(batch.Values), 2*scansPerRead)
		}
	}
	if err := device.StopStream(); err != nil {
		t.Fatal(err)
	}
	if _, err := device.ReadStream(); !errors.Is(err, ErrStreamNotInitialized) {
		t.Errorf("ReadStream after StopStream: got %v, want %v", err, ErrStreamNotInitialized)
	}
	values, _, err := device.StreamBurst([]int{0}, 1000, 100)
	if err != nil || len(values) != 100 {
		t.Errorf("StreamBurst = %d values, %v; want 100", len(values), err)
	}
	if _, err := device.StartStream([]int{0}, scansPerRead, 1000); err != nil {
		t.Fatal(err)
	}
	if err := CloseAll(); err != nil {
		t.Fatal(err)
	}
	if _, err := device.ReadStream(); !errors.Is(err, ErrStreamNotInitialized) {
		t.Errorf("ReadStream after CloseAll: got %v, want %v", err, ErrStreamNotInitialized)
	}
}
