//go:build darwin || linux || windows

package goljm

import "fmt"

// The stream-out calls don't take the device's stream lock, so a goroutine can keep
// a stream-out queue full while another blocks in Stream.Read.

// streamOutCount is how many stream-outs a T-series device has.
const streamOutCount = 4

// InitializeAperiodicStreamOut sets up stream-out index (0 to 3) to write targetAddress,
// such as DAC0's, from values you supply later with WriteAperiodicStreamOut.
// Start the stream with StartStream, including the stream-out's address in the scan list.
func (d *Device) InitializeAperiodicStreamOut(index, targetAddress int, scanRate float64) error {
	cTarget, err := checkStreamOut(index, targetAddress)
	if err != nil {
		return err
	}
	return check(ljmInitializeAperiodicStreamOut(d.handle, int32(index), cTarget, scanRate))
}

// WriteAperiodicStreamOut queues values on an aperiodic stream-out.
// It returns how many more values LJM's queue can take.
func (d *Device) WriteAperiodicStreamOut(index int, values []float64) (int, error) {
	if err := checkStreamOutIndex(index); err != nil {
		return 0, err
	}
	if err := checkCount(len(values)); err != nil {
		return 0, err
	}
	var room int32
	err := check(ljmWriteAperiodicStreamOut(d.handle, int32(index), int32(len(values)), &values[0], &room))
	return returnUnlessFailed(int(room), err)
}

// PeriodicStreamOut sets up stream-out index (0 to 3) to write values to targetAddress
// in a loop, one value per scan. values is one period of the waveform.
func (d *Device) PeriodicStreamOut(index, targetAddress int, scanRate float64, values []float64) error {
	cTarget, err := checkStreamOut(index, targetAddress)
	if err != nil {
		return err
	}
	if err := checkCount(len(values)); err != nil {
		return err
	}
	return check(ljmPeriodicStreamOut(d.handle, int32(index), cTarget, scanRate, int32(len(values)), &values[0]))
}

func checkStreamOut(index, targetAddress int) (int32, error) {
	if err := checkStreamOutIndex(index); err != nil {
		return 0, err
	}
	return toCAddress(targetAddress)
}

func checkStreamOutIndex(index int) error {
	if index < 0 || index >= streamOutCount {
		return fmt.Errorf("goljm: stream-out index %d must be 0 to %d", index, streamOutCount-1)
	}
	return nil
}
