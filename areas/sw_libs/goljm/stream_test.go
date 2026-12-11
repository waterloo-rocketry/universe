//go:build darwin || linux || windows

package goljm_test

import (
	"errors"
	"os"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm"
)

// LJM's demo device can't stream, so without hardware these tests cover the error paths.

func TestDemoDeviceCannotStream(t *testing.T) {
	tests := []struct {
		name string
		call func(*goljm.Device) error
		want error
	}{
		{"StartStream", func(d *goljm.Device) error { _, err := d.StartStream([]int{0, 2}, 25, 1000); return err }, goljm.ErrCouldNotStartStream},
		{"StreamBurst", func(d *goljm.Device) error { _, _, err := d.StreamBurst([]int{0, 2}, 100, 10); return err }, goljm.ErrCouldNotStartStream},
		{"StreamTCPReceiveBuffer", func(d *goljm.Device) error { _, _, err := d.StreamTCPReceiveBuffer(); return err }, goljm.ErrStreamNotInitialized},
		{"ReadStream", func(d *goljm.Device) error { _, err := d.ReadStream(); return err }, goljm.ErrStreamNotInitialized},
		{"ReadStream after a failed StartStream", func(d *goljm.Device) error {
			_, _ = d.StartStream([]int{0, 2}, 25, 1000)
			_, err := d.ReadStream()
			return err
		}, goljm.ErrStreamNotInitialized},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(openDemo(t)); !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
		})
	}
}

func TestReadStreamAfterClose(t *testing.T) {
	if _, err := openClosedDemo(t).ReadStream(); !errors.Is(err, goljm.ErrDeviceNotOpen) {
		t.Errorf("got %v, want %v", err, goljm.ErrDeviceNotOpen)
	}
}

func TestStreamArgumentsAreValidatedBeforeLJM(t *testing.T) {
	tests := []struct {
		name string
		call func(*goljm.Device) error
	}{
		{"empty scan list", func(d *goljm.Device) error { _, err := d.StartStream(nil, 25, 1000); return err }},
		{"zero scans per read", func(d *goljm.Device) error { _, err := d.StartStream([]int{0}, 0, 1000); return err }},
		{"read past a C int", func(d *goljm.Device) error { _, err := d.StartStream([]int{0, 2}, 1<<30, 1000); return err }},
		{"address out of range", func(d *goljm.Device) error { _, err := d.StartStream([]int{0, 70000}, 25, 1000); return err }},
		{"burst of zero scans", func(d *goljm.Device) error { _, _, err := d.StreamBurst([]int{0}, 100, 0); return err }},
		{"burst with no address", func(d *goljm.Device) error { _, _, err := d.StreamBurst(nil, 100, 10); return err }},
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

// TestStreamOnT7 streams from a real T7 over USB. Set GOLJM_T7=1 to run it.
// It is one scenario, not a table: each step needs the stream state the last one left.
func TestStreamOnT7(t *testing.T) {
	if os.Getenv("GOLJM_T7") != "1" {
		t.Skip("set GOLJM_T7=1 with a T7 on USB")
	}
	requireLJM(t)
	device, err := goljm.OpenS("T7", "USB", goljm.IdentifierAny)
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
	stopStreamTwice(t, device)
	drainStoppedStream(t, device, scansPerRead)
	values, _, err := device.StreamBurst([]int{0}, 1000, 100)
	if err != nil || len(values) != 100 {
		t.Errorf("StreamBurst = %d values, %v; want 100", len(values), err)
	}
	if _, err := device.StartStream([]int{0}, scansPerRead, 1000); err != nil {
		t.Fatal(err)
	}
	if err := goljm.CloseAll(); err != nil {
		t.Fatal(err)
	}
	if _, err := device.ReadStream(); !errors.Is(err, goljm.ErrDeviceNotOpen) {
		t.Errorf("ReadStream after CloseAll: got %v, want %v", err, goljm.ErrDeviceNotOpen)
	}
	stopLeftoverStream(t)
}

// stopStreamTwice stops a running stream, then stops it again. The second call finds
// no stream, so it may pass on LJM's STREAM_NOT_RUNNING.
func stopStreamTwice(t *testing.T, device *goljm.Device) {
	t.Helper()
	if err := device.StopStream(); err != nil {
		t.Fatal(err)
	}
	if err := device.StopStream(); err != nil && !errors.Is(err, goljm.ErrStreamNotRunning) {
		t.Fatal(err)
	}
}

// drainStoppedStream reads what LJM kept after StopStream until LJM reports an error.
// Each read must still hold a whole batch, because the buffer keeps the stream's size.
func drainStoppedStream(t *testing.T, device *goljm.Device, scansPerRead int) {
	t.Helper()
	for reads := 0; ; reads++ {
		batch, err := device.ReadStream()
		var ljmErr goljm.Error
		if errors.As(err, &ljmErr) && !ljmErr.IsWarning() {
			t.Logf("read %d batches after StopStream, then %v", reads, err)
			return
		}
		if err != nil || len(batch.Values) != 2*scansPerRead {
			t.Fatalf("ReadStream after StopStream = %d values, %v", len(batch.Values), err)
		}
		if reads > 1000 {
			t.Fatal("ReadStream kept returning data after StopStream")
		}
	}
}

// stopLeftoverStream stops, from a new handle, the stream that CloseAll may have left running,
// as a program recovering from STREAM_IS_ACTIVE would.
func stopLeftoverStream(t *testing.T) {
	t.Helper()
	device, err := goljm.OpenS("T7", "USB", goljm.IdentifierAny)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	if err := device.StopStream(); err != nil && !errors.Is(err, goljm.ErrStreamNotRunning) {
		t.Fatal(err)
	}
}
