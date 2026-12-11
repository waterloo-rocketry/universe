//go:build darwin || linux || windows

package goljm

import (
	"fmt"
	"math"
)

// Stream-out methods don't take streamMutex, so they can run during ReadStream.

// InitializeAperiodicStreamOut configures stream-out number index to write to targetAddress
// (LJM_InitializeAperiodicStreamOut). T-series devices have at most 4 stream-outs.
// Supply the values with [Device.WriteAperiodicStreamOut]. Then call [Device.StartStream]
// with the stream-out address in the scan list.
// It is safe to call while another goroutine is in [Device.ReadStream].
func (d *Device) InitializeAperiodicStreamOut(index, targetAddress int, scanRate float64) error {
	cIndex, cTarget, err := toCStreamOut(index, targetAddress)
	if err != nil {
		return err
	}
	return check(ljmInitializeAperiodicStreamOut(d.handle, cIndex, cTarget, scanRate))
}

// WriteAperiodicStreamOut adds values to the queue of an aperiodic stream-out
// (LJM_WriteAperiodicStreamOut). It returns the number of values that the queue can still accept.
// values must not be empty. Call [Device.InitializeAperiodicStreamOut] first.
// It is safe to call while another goroutine is in [Device.ReadStream].
func (d *Device) WriteAperiodicStreamOut(index int, values []float64) (int, error) {
	cIndex, err := toCStreamOutIndex(index)
	if err != nil {
		return 0, err
	}
	if err := checkCount(len(values)); err != nil {
		return 0, err
	}
	var room int32
	err = check(ljmWriteAperiodicStreamOut(d.handle, cIndex, int32(len(values)), &values[0], &room))
	return returnUnlessFailed(int(room), err)
}

// PeriodicStreamOut configures stream-out number index to write values to targetAddress
// in a loop (LJM_PeriodicStreamOut). values is one period of the waveform, and must not be empty.
// It is safe to call while another goroutine is in [Device.ReadStream].
func (d *Device) PeriodicStreamOut(index, targetAddress int, scanRate float64, values []float64) error {
	cIndex, cTarget, err := toCStreamOut(index, targetAddress)
	if err != nil {
		return err
	}
	if err := checkCount(len(values)); err != nil {
		return err
	}
	return check(ljmPeriodicStreamOut(d.handle, cIndex, cTarget, scanRate, int32(len(values)), &values[0]))
}

func toCStreamOut(index, targetAddress int) (cIndex, cTarget int32, err error) {
	if cIndex, err = toCStreamOutIndex(index); err != nil {
		return 0, 0, err
	}
	cTarget, err = toCAddress(targetAddress)
	return cIndex, cTarget, err
}

// toCStreamOutIndex rejects an index that would wrap in a C int. LJM checks the range.
func toCStreamOutIndex(index int) (int32, error) {
	if index < math.MinInt32 || index > math.MaxInt32 {
		return 0, fmt.Errorf("goljm: stream-out index %d doesn't fit a C int", index)
	}
	return int32(index), nil
}
