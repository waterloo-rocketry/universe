//go:build darwin || linux || windows

package goljm

import (
	"fmt"
	"math"
)

// StreamBatch is the result of one [Device.ReadStream].
type StreamBatch struct {
	// Values holds the scans in order, interleaved: each scan's values are together, in scan-list order.
	// For the scan list [AIN0, AIN1], Values is
	// [AIN0 scan 0, AIN1 scan 0, AIN0 scan 1, AIN1 scan 1, ...].
	// It has scans * len(scanList) values. A sample that LJM lost can read -9999 (LJM_DUMMY_VALUE).
	Values []float64
	// DeviceBacklog is the number of scans in the device buffer. A healthy stream keeps it near 0.
	DeviceBacklog int
	// LJMBacklog is the number of scans in the LJM buffer after this read. A healthy stream keeps it near 0.
	LJMBacklog int
}

// StartStream starts a stream of the addresses in scanList at scanRate scans per second
// (LJM_eStreamStart). It returns the actual scan rate, which can differ from scanRate.
// Each [Device.ReadStream] then returns scansPerRead scans.
// scanList must not be empty, and scansPerRead must be 1 or more.
//
// Configure range, resolution and other input settings before the call.
//
// If a stream is already running, the device returns STREAM_IS_ACTIVE.
// [Device.StopStream] stops that stream.
// Call the stream methods from one goroutine.
func (d *Device) StartStream(scanList []int, scansPerRead int, scanRate float64) (float64, error) {
	addresses, err := checkScan(scanList, scansPerRead)
	if err != nil {
		return 0, err
	}
	d.streamMutex.Lock()
	defer d.streamMutex.Unlock()
	actualRate := scanRate
	code := ljmEStreamStart(d.handle, int32(scansPerRead), int32(len(addresses)), &addresses[0], &actualRate)
	err = check(code)
	if failed(err) {
		// LJM may have cleared or resized its buffer, so don't read with the old size.
		d.streamValuesPerRead.Store(0)
		return 0, err
	}
	d.streamValuesPerRead.Store(int64(scansPerRead * len(addresses)))
	return actualRate, err
}

// ReadStream waits for the next scans of the stream and returns them (LJM_eStreamRead).
// A lost scan has [DummyValue] in each value.
//
// After [Device.StopStream], it can still return scans that LJM collected before the stop.
//
// Errors:
//   - [ErrStreamNotInitialized]: there is no successful [Device.StartStream],
//     or a [Device.StreamBurst] came after it.
//   - [ErrDeviceNotOpen]: d is closed.
//   - [ErrNoScansReturned]: LJM_STREAM_SCANS_RETURN is set to all-or-none,
//     and not enough scans are ready.
//
// If the device stops sending, the call times out. LJM calculates the timeout from the
// scan rate. If LJM_STREAM_RECEIVE_TIMEOUT_MODE is manual and
// LJM_STREAM_RECEIVE_TIMEOUT_MS is 0, there is no timeout.
//
// Call the stream methods from one goroutine.
func (d *Device) ReadStream() (StreamBatch, error) {
	d.streamMutex.Lock()
	defer d.streamMutex.Unlock()
	valuesPerRead := d.streamValuesPerRead.Load()
	if valuesPerRead == 0 {
		if d.handle == closedHandle {
			return StreamBatch{}, ErrDeviceNotOpen
		}
		return StreamBatch{}, ErrStreamNotInitialized
	}
	values := make([]float64, valuesPerRead)
	var deviceBacklog, ljmBacklog int32
	err := check(ljmEStreamRead(d.handle, &values[0], &deviceBacklog, &ljmBacklog))
	if failed(err) {
		return StreamBatch{}, err
	}
	return StreamBatch{Values: values, DeviceBacklog: int(deviceBacklog), LJMBacklog: int(ljmBacklog)}, err
}

// StopStream stops the stream on the device (LJM_eStreamStop). LJM keeps the data that
// it collected, for [Device.ReadStream].
//
// It also stops a stream that another handle or program started.
// If no stream is running, it can return [ErrStreamNotRunning].
// Call the stream methods from one goroutine.
func (d *Device) StopStream() error {
	return check(ljmEStreamStop(d.handle))
}

// StreamBurst collects numScans scans and then stops the stream (LJM_StreamBurst).
// It returns the values, ordered as in [StreamBatch], and the actual scan rate.
// scanList must not be empty, and numScans must be 1 or more.
// It blocks for at least numScans divided by the scan rate, in seconds.
//
// It discards the data of an earlier stream.
// Call the stream methods from one goroutine.
func (d *Device) StreamBurst(scanList []int, scanRate float64, numScans int) ([]float64, float64, error) {
	addresses, err := checkScan(scanList, numScans)
	if err != nil {
		return nil, 0, err
	}
	d.streamMutex.Lock()
	defer d.streamMutex.Unlock()
	// A burst starts and stops its own stream in LJM, which replaces any earlier stream buffer.
	d.streamValuesPerRead.Store(0)
	values := make([]float64, numScans*len(addresses))
	actualRate := scanRate
	err = check(ljmStreamBurst(d.handle, int32(len(addresses)), &addresses[0], &actualRate, uint32(numScans), &values[0]))
	if failed(err) {
		return nil, 0, err
	}
	return values, actualRate, err
}

// StreamTCPReceiveBuffer returns the capacity of the TCP receive buffer, and the number
// of bytes now in it (LJM_GetStreamTCPReceiveBufferStatus).
// d must be running a TCP stream.
func (d *Device) StreamTCPReceiveBuffer() (sizeBytes, backlogBytes int, err error) {
	var size, backlog uint32
	err = check(ljmGetStreamTCPReceiveBufferStatus(d.handle, &size, &backlog))
	if failed(err) {
		return 0, 0, err
	}
	return int(size), int(backlog), err
}

// maxStreamValues caps the values in one read, so the buffer size can't overflow a C int.
const maxStreamValues = math.MaxInt32

// checkScan validates a scan list and a scan count and converts the addresses for LJM.
func checkScan(scanList []int, scans int) ([]int32, error) {
	if len(scanList) == 0 || scans <= 0 || scans > maxStreamValues/len(scanList) {
		return nil, fmt.Errorf("goljm: stream needs at least one address and 1 to %d scans", maxStreamValues/max(len(scanList), 1))
	}
	return toCAddresses(scanList)
}
