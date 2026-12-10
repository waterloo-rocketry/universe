//go:build darwin || linux || windows

package goljm

import (
	"errors"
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

// errStreamReplaced reports a Read or Stop on a Stream that is no longer the device's stream.
var errStreamReplaced = errors.New("goljm: stream was stopped or replaced")

// Stream is a running stream on a device, from Device.StartStream.
// Read it from one goroutine. Stop may be called from another; it waits for a Read in progress.
type Stream struct {
	device        *Device
	valuesPerRead int
}

// StreamBatch is the data from one Stream.Read.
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
func (d *Device) StartStream(scanList []int, scansPerRead int, scanRate float64) (*Stream, float64, error) {
	addresses, err := checkScan(scanList, scansPerRead)
	if err != nil {
		return nil, 0, err
	}
	d.streamMutex.Lock()
	defer d.streamMutex.Unlock()
	actualRate := scanRate
	code := ljmEStreamStart(d.handle, int32(scansPerRead), int32(len(addresses)), &addresses[0], &actualRate)
	err = check(code)
	if failed(err) {
		return nil, 0, err
	}
	d.stream = &Stream{device: d, valuesPerRead: scansPerRead * len(addresses)}
	return d.stream, actualRate, err
}

// Read waits for the next scansPerRead scans and returns them.
// A lost scan holds DummyValue in each of its values.
func (s *Stream) Read() (StreamBatch, error) {
	d := s.device
	d.streamMutex.Lock()
	defer d.streamMutex.Unlock()
	if d.stream != s {
		return StreamBatch{}, errStreamReplaced
	}
	values := make([]float64, s.valuesPerRead)
	var deviceBacklog, ljmBacklog int32
	err := check(ljmEStreamRead(d.handle, &values[0], &deviceBacklog, &ljmBacklog))
	if failed(err) {
		return StreamBatch{}, err
	}
	return StreamBatch{Values: values, DeviceBacklog: int(deviceBacklog), LJMBacklog: int(ljmBacklog)}, err
}

// Stop stops the stream. Data that LJM already collected is lost.
// It waits for a Read in progress, up to LJM's stream read timeout.
// The Stream is released even if LJM returns an error, so a new StartStream can follow.
func (s *Stream) Stop() error {
	d := s.device
	d.streamMutex.Lock()
	defer d.streamMutex.Unlock()
	if d.stream != s {
		return errStreamReplaced
	}
	d.stream = nil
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
