//go:build darwin || linux || windows

package goljm

import (
	"fmt"
	"math"
)

// Stream values with special meanings.
const (
	// DummyValue (LJM_DUMMY_VALUE) fills every value of a scan that was lost
	// when the device's buffer overflowed. The scan keeps its place, so later scans keep their times.
	DummyValue = -9999.0
	// ScanNotRead (LJM_SCAN_NOT_READ) marks a value that LJM didn't receive.
	ScanNotRead = -8888.0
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
// Read the data with ReadStream from one goroutine; StopStream may be called from another.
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
		return 0, err
	}
	d.streamValuesPerRead = scansPerRead * len(addresses)
	return actualRate, err
}

// ReadStream waits for the next scansPerRead scans of the running stream and returns them.
// A lost scan holds DummyValue in each of its values.
// With no stream running, it returns ErrStreamNotInitialized.
func (d *Device) ReadStream() (StreamBatch, error) {
	d.streamMutex.Lock()
	defer d.streamMutex.Unlock()
	if d.streamValuesPerRead == 0 {
		return StreamBatch{}, ErrStreamNotInitialized
	}
	values := make([]float64, d.streamValuesPerRead)
	var deviceBacklog, ljmBacklog int32
	err := check(ljmEStreamRead(d.handle, &values[0], &deviceBacklog, &ljmBacklog))
	if failed(err) {
		return StreamBatch{}, err
	}
	return StreamBatch{Values: values, DeviceBacklog: int(deviceBacklog), LJMBacklog: int(ljmBacklog)}, err
}

// StopStream stops the stream. Data that LJM already collected is lost.
// It waits for a ReadStream in progress, up to LJM's stream read timeout.
// The stream is released even if LJM returns an error, so a new StartStream can follow.
// It always calls LJM, so a retry can stop a stream that a failed StopStream left running;
// with no stream running, it returns whatever LJM returns (nil from the demo device).
func (d *Device) StopStream() error {
	d.streamMutex.Lock()
	defer d.streamMutex.Unlock()
	d.streamValuesPerRead = 0
	return check(ljmEStreamStop(d.handle))
}

// StreamBurst streams numScans scans and stops, blocking for about numScans/scanRate seconds.
// It returns the interleaved values, as in StreamBatch.Values, and the rate the device ran at.
func (d *Device) StreamBurst(scanList []int, scanRate float64, numScans int) ([]float64, float64, error) {
	addresses, err := checkScan(scanList, numScans)
	if err != nil {
		return nil, 0, err
	}
	d.streamMutex.Lock()
	defer d.streamMutex.Unlock()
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
