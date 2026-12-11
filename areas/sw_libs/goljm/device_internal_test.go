//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"testing"
)

// These tests replace LJM's calls with fakes that return a warning, which real LJM
// doesn't do on demand. They are internal tests because those calls are package variables.

func TestCloseOnWarningStillClosesTheDevice(t *testing.T) {
	saved := ljmClose
	t.Cleanup(func() { ljmClose = saved })
	ljmClose = func(int32) int32 { return int32(warningsBegin) }

	device := track(&Device{handle: 1})
	err := device.Close()

	if !errors.Is(err, warningsBegin) {
		t.Errorf("Close = %v, want %v", err, warningsBegin)
	}
	// LJM closed the device, so a later Open can be given handle 1.
	if device.handle != closedHandle {
		t.Errorf("handle = %d after Close, want %d", device.handle, closedHandle)
	}
	if tracked(device) {
		t.Error("Close left the Device for CloseAll to mark, which leaks it")
	}
}

func TestInfoOnWarningReturnsTheDetails(t *testing.T) {
	saved := ljmGetHandleInfo
	t.Cleanup(func() { ljmGetHandleInfo = saved })
	ljmGetHandleInfo = func(_ int32, deviceType, connectionType, serialNumber, ipAddress, port, maxBytesPerMB *int32) int32 {
		*deviceType, *connectionType, *serialNumber = int32(DeviceT7), int32(ConnectionUSB), -2
		*ipAddress, *port, *maxBytesPerMB = 0, 1, 64
		return int32(warningsBegin)
	}

	info, err := (&Device{handle: 1}).Info()

	want := HandleInfo{DeviceType: DeviceT7, ConnectionType: ConnectionUSB, SerialNumber: -2, Port: 1, MaxBytesPerMB: 64}
	if info != want || !errors.Is(err, warningsBegin) {
		t.Errorf("Info = %+v, %v; want %+v, %v", info, err, want, warningsBegin)
	}
}

// tracked reports whether CloseAll would still mark d closed.
func tracked(d *Device) bool {
	openMutex.Lock()
	defer openMutex.Unlock()
	_, ok := openDevices[d]
	return ok
}
