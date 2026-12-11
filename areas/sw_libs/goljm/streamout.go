//go:build darwin || linux || windows

package goljm

import (
	"fmt"
	"math"
)

// The stream-out calls don't take the device's stream lock, so a goroutine can keep
// a stream-out queue full while another blocks in ReadStream.

// InitializeAperiodicStreamOut sets up stream-out index to write targetAddress,
// such as DAC0's, from values you supply later with WriteAperiodicStreamOut.
// Start the stream with StartStream, including the stream-out's address in the scan list.
func (d *Device) InitializeAperiodicStreamOut(index, targetAddress int, scanRate float64) error {
	cIndex, cTarget, err := toCStreamOut(index, targetAddress)
	if err != nil {
		return err
	}
	return check(ljmInitializeAperiodicStreamOut(d.handle, cIndex, cTarget, scanRate))
}

// WriteAperiodicStreamOut queues values on an aperiodic stream-out.
// It returns how many more values LJM's queue can take.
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

// PeriodicStreamOut sets up stream-out index to write values to targetAddress
// in a loop, one value per scan. values is one period of the waveform.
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

// toCStreamOutIndex converts a stream-out index for LJM, which checks the range itself.
// It only rejects an index that a C int can't hold, which would otherwise wrap to a valid one.
func toCStreamOutIndex(index int) (int32, error) {
	if index < math.MinInt32 || index > math.MaxInt32 {
		return 0, fmt.Errorf("goljm: stream-out index %d doesn't fit a C int", index)
	}
	return int32(index), nil
}
