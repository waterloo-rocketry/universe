//go:build darwin || linux || windows

package goljm

import (
	"fmt"
	"math"
)

// StreamBatch is the data from one Device.ReadStream.
type StreamBatch struct {
	// Values holds scansPerRead scans, each with one value per scan-list address, in scan-list order.
	Values []float64
	// DeviceBacklog is the number of scans left in the device's buffer. It should stay near 0.
	DeviceBacklog int
	// LJMBacklog is the number of scans left in LJM's buffer after this read. It should stay near 0.
	LJMBacklog int
}

// StartStream starts streaming the scan list's addresses at scanRate scans per second.
// It returns the rate the device actually runs at, which can differ from scanRate.
// Configure the inputs (range, resolution and so on) by writing registers first.
// Read the data with ReadStream, and end the stream with StopStream, all from one goroutine.
// Close doesn't stop the stream, so call StopStream before it.
// If another program or handle left a stream running, the device answers STREAM_IS_ACTIVE; StopStream clears it.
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

// ReadStream waits for the next scansPerRead scans of the stream and returns them.
// A lost scan holds DummyValue in each of its values.
// After StopStream it still calls LJM, which may return the scans it collected before the stop;
// only StartStream, StreamBurst and Close change or clear that buffer.
// Before any StartStream, or after a failed one or a StreamBurst, it returns ErrStreamNotInitialized,
// and after Close it returns ErrDeviceNotOpen: the codes LJM_eStreamRead returns in those cases.
// goljm returns them without calling LJM, because it has no buffer size to give LJM.
// If the device stops sending, it times out after a time LJM calculates from the scan rate,
// unless LJM_STREAM_RECEIVE_TIMEOUT_MODE is set to manual with LJM_STREAM_RECEIVE_TIMEOUT_MS at 0.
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

// StopStream stops the device's stream, like LJM_eStreamStop. LJM keeps the data it already
// collected, and ReadStream may still return it.
// It always calls LJM, so it also stops a stream that a failed StopStream, another handle
// or another program left running. It returns LJM's error unchanged: a device with no stream
// running may answer ErrStreamNotRunning.
func (d *Device) StopStream() error {
	return check(ljmEStreamStop(d.handle))
}

// StreamBurst streams numScans scans and stops, blocking for about numScans/scanRate seconds.
// It returns the interleaved values, as in StreamBatch.Values, and the rate the device ran at.
// Call it from the goroutine that uses the device's stream; see the package doc's Goroutines.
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

// StreamTCPReceiveBuffer returns the size of LJM's receive buffer for a TCP stream,
// and how many bytes are waiting in it.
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
