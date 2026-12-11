//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"unsafe"
)

// These tests replace LJM's stream calls with a fake, so the stream handling runs without a T7.
// They are internal tests because those calls are package variables. TestStreamOnT7 covers real LJM.

// fakeStream acts like LJM's stream calls: a successful start sets the read size,
// which lasts after a stop, and each read fills that many values.
type fakeStream struct {
	scanList     []int32
	scansPerRead int32
	// startCode and readCode are what the fake's start and read return.
	startCode, readCode int32
}

// fakeActualRate is the scan rate the fake reports, unlike any rate the tests ask for.
const fakeActualRate = 999.5

// useFakeStream replaces LJM's stream calls with a fakeStream until the test ends.
// Tests that use it must not run in parallel.
func useFakeStream(t *testing.T) *fakeStream {
	t.Helper()
	start, read, stop, burst := ljmEStreamStart, ljmEStreamRead, ljmEStreamStop, ljmStreamBurst
	t.Cleanup(func() { ljmEStreamStart, ljmEStreamRead, ljmEStreamStop, ljmStreamBurst = start, read, stop, burst })

	fake := &fakeStream{}
	ljmEStreamStart = func(_, scansPerRead, numAddresses int32, scanList *int32, scanRate *float64) int32 {
		if fake.startCode == 0 {
			fake.scanList = slices.Clone(unsafe.Slice(scanList, numAddresses))
			fake.scansPerRead = scansPerRead
			*scanRate = fakeActualRate
		}
		return fake.startCode
	}
	ljmEStreamRead = func(_ int32, data *float64, deviceBacklog, ljmBacklog *int32) int32 {
		fillScans(unsafe.Slice(data, len(fake.scanList)*int(fake.scansPerRead)), fake.scanList)
		*deviceBacklog, *ljmBacklog = 3, 4
		return fake.readCode
	}
	ljmEStreamStop = func(int32) int32 { return 0 }
	ljmStreamBurst = func(_, numAddresses int32, scanList *int32, scanRate *float64, numScans uint32, data *float64) int32 {
		fake.scanList = nil // a burst replaces LJM's stream buffer
		fillScans(unsafe.Slice(data, int(numAddresses)*int(numScans)), unsafe.Slice(scanList, numAddresses))
		*scanRate = fakeActualRate
		return 0
	}
	return fake
}

// fillScans gives each value the address it was read from, so the order of the values shows.
func fillScans(values []float64, scanList []int32) {
	for i := range values {
		values[i] = float64(scanList[i%len(scanList)])
	}
}

func startFakeStream(t *testing.T) *Device {
	t.Helper()
	device := &Device{handle: 1}
	if _, err := device.StartStream([]int{0, 2}, 3, 1000); err != nil {
		t.Fatal(err)
	}
	return device
}

func TestStartStreamPassesTheScanAndReturnsLJMsRate(t *testing.T) {
	fake := useFakeStream(t)
	rate, err := (&Device{handle: 1}).StartStream([]int{0, 2}, 3, 1000)
	if err != nil || rate != fakeActualRate {
		t.Errorf("StartStream = %v, %v; want %v, nil", rate, err, fakeActualRate)
	}
	if !slices.Equal(fake.scanList, []int32{0, 2}) || fake.scansPerRead != 3 {
		t.Errorf("LJM got scan list %v and %d scans per read, want [0 2] and 3", fake.scanList, fake.scansPerRead)
	}
}

func TestReadStreamReturnsLJMsBatch(t *testing.T) {
	tests := []struct {
		name    string
		wantErr error // also the code the fake returns
		want    StreamBatch
	}{
		{"success", nil, StreamBatch{Values: []float64{0, 2, 0, 2, 0, 2}, DeviceBacklog: 3, LJMBacklog: 4}},
		{"warning", warningsBegin, StreamBatch{Values: []float64{0, 2, 0, 2, 0, 2}, DeviceBacklog: 3, LJMBacklog: 4}},
		{"failure", ErrLJMBufferFull, StreamBatch{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := useFakeStream(t)
			device := startFakeStream(t)
			if test.wantErr != nil {
				fake.readCode = int32(test.wantErr.(Error))
			}
			batch, err := device.ReadStream()
			if !reflect.DeepEqual(batch, test.want) || !errors.Is(err, test.wantErr) {
				t.Errorf("ReadStream = %+v, %v; want %+v, %v", batch, err, test.want, test.wantErr)
			}
		})
	}
}

func TestReadStreamAfterStopStreamKeepsTheBatchSize(t *testing.T) {
	useFakeStream(t)
	device := startFakeStream(t)
	if err := device.StopStream(); err != nil {
		t.Fatal(err)
	}
	if batch, err := device.ReadStream(); err != nil || len(batch.Values) != 6 {
		t.Errorf("ReadStream = %d values, %v; want 6, nil", len(batch.Values), err)
	}
}

func TestReadStreamNeedsTheLatestStreamToHaveStarted(t *testing.T) {
	tests := []struct {
		name    string
		replace func(*Device, *fakeStream)
	}{
		{"after a failed StartStream", func(d *Device, fake *fakeStream) {
			fake.startCode = int32(ErrCouldNotStartStream)
			_, _ = d.StartStream([]int{0}, 5, 1000)
		}},
		{"after StreamBurst", func(d *Device, _ *fakeStream) { _, _, _ = d.StreamBurst([]int{0}, 1000, 5) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := useFakeStream(t)
			device := startFakeStream(t)
			test.replace(device, fake)
			// A read with the old stream's size could overrun LJM's new buffer.
			if _, err := device.ReadStream(); !errors.Is(err, ErrStreamNotInitialized) {
				t.Errorf("ReadStream = %v, want %v", err, ErrStreamNotInitialized)
			}
		})
	}
}

func TestStreamBurstReturnsTheScansAndLJMsRate(t *testing.T) {
	useFakeStream(t)
	values, rate, err := (&Device{handle: 1}).StreamBurst([]int{1, 5}, 100, 2)
	if want := []float64{1, 5, 1, 5}; err != nil || !slices.Equal(values, want) || rate != fakeActualRate {
		t.Errorf("StreamBurst = %v, %v, %v; want %v, %v, nil", values, rate, err, want, fakeActualRate)
	}
}
