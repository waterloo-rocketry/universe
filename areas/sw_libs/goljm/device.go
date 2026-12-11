//go:build darwin || linux || windows

package goljm

import (
	"net/netip"
	"sync"
	"sync/atomic"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/cabi"
)

// closedHandle stops a closed Device from reaching a new device with the same handle number.
const closedHandle = -1

// Device is an open connection to a LabJack device. Get one from [Open] or [OpenS].
// The zero Device is not a valid connection.
//
// A Device is safe for concurrent use, except for [Device.Close].
// See Concurrency in the package documentation.
type Device struct {
	handle int32

	// streamMutex is a guard against misuse from several goroutines: it keeps StartStream
	// from replacing the stream while ReadStream has LJM fill a buffer sized for the old one.
	// StopStream and Close don't take it, so they never wait for a read.
	streamMutex sync.Mutex
	// streamValuesPerRead is the values in one ReadStream: ScansPerRead times the scan-list length
	// that the last successful StartStream gave LJM. LJM sizes every eStreamRead from those values,
	// including reads of the data it keeps after StopStream, so StopStream leaves this unchanged.
	// It is 0 before any stream, and after a failed StartStream, a StreamBurst or Close,
	// because LJM's buffer may then have another size or none.
	streamValuesPerRead atomic.Int64
}

// OpenS opens a device (LJM_OpenS). The arguments are not case-sensitive.
// "ANY" or "" matches any value.
//
//   - deviceType: "T4", "T7", "T8" or "ANY".
//   - connectionType: "USB", "TCP", "ETHERNET", "WIFI" or "ANY".
//   - identifier: a serial number, IP address or device name, [IdentifierAny], or [DemoMode].
//     Device names cannot contain periods.
//
// If LJM finds the device but cannot communicate with it, the error is [ErrAttrLoadCommFailure].
func OpenS(deviceType, connectionType, identifier string) (*Device, error) {
	if err := checkNoNUL(deviceType, connectionType, identifier); err != nil {
		return nil, err
	}
	if err := Load(); err != nil {
		return nil, err
	}
	var handle int32
	if err := check(ljmOpenS(deviceType, connectionType, identifier, &handle)); err != nil {
		return nil, err
	}
	return track(&Device{handle: handle}), nil
}

// Open is [OpenS] with typed device and connection types (LJM_Open).
func Open(deviceType DeviceType, connectionType ConnectionType, identifier string) (*Device, error) {
	if err := checkNoNUL(identifier); err != nil {
		return nil, err
	}
	if err := Load(); err != nil {
		return nil, err
	}
	var handle int32
	if err := check(ljmOpen(int32(deviceType), int32(connectionType), identifier, &handle)); err != nil {
		return nil, err
	}
	return track(&Device{handle: handle}), nil
}

// HandleInfo describes an open device.
type HandleInfo struct {
	DeviceType     DeviceType
	ConnectionType ConnectionType
	SerialNumber   int
	// IPAddress is the zero Addr if the connection is not TCP.
	IPAddress netip.Addr
	// Port is the TCP port, or the USB pipe.
	Port int
	// MaxBytesPerMB is the maximum Modbus packet size on this connection.
	MaxBytesPerMB int
}

// Info returns the details that LJM recorded when it opened the device (LJM_GetHandleInfo).
// It does not communicate with the device, so it does not show later changes
// to the serial number or IP address.
func (d *Device) Info() (HandleInfo, error) {
	var deviceType, connectionType, serialNumber, ipAddress, port, maxBytesPerMB int32
	code := ljmGetHandleInfo(d.handle, &deviceType, &connectionType, &serialNumber, &ipAddress, &port, &maxBytesPerMB)
	err := check(code)
	if failed(err) {
		return HandleInfo{}, err
	}
	return HandleInfo{
		DeviceType:     DeviceType(deviceType),
		ConnectionType: ConnectionType(connectionType),
		SerialNumber:   int(serialNumber),
		IPAddress:      cabi.IPv4(uint32(ipAddress)),
		Port:           int(port),
		MaxBytesPerMB:  int(maxBytesPerMB),
	}, err
}

// Close closes the connection (LJM_Close). Later calls on d return [ErrDeviceNotOpen].
//
// Close is not safe to call while another call uses d. LJM can give the same handle
// number to a later Open.
func (d *Device) Close() error {
	err := check(ljmClose(d.handle))
	if failed(err) {
		return err
	}
	d.streamValuesPerRead.Store(0)
	// On a warning LJM still closed the device, so d must not reach the next one to get its handle.
	d.handle = closedHandle
	untrack(d)
	return err
}

// CloseAll closes all devices that this process opened (LJM_CloseAll).
// Their later calls return [ErrDeviceNotOpen], even if CloseAll returns an error.
//
// CloseAll is not safe to call while another call uses a Device, or while [Open] or [OpenS] runs.
func CloseAll() error {
	if err := Load(); err != nil {
		return err
	}
	openMutex.Lock()
	devices := openDevices
	openDevices = map[*Device]struct{}{}
	openMutex.Unlock()
	err := check(ljmCloseAll())
	// Even if LJM failed: a later Open can reuse a handle number.
	for d := range devices {
		d.streamValuesPerRead.Store(0)
		d.handle = closedHandle
	}
	return err
}

// openDevices holds the Devices that CloseAll must mark closed.
var (
	openMutex   sync.Mutex
	openDevices = map[*Device]struct{}{}
)

func track(d *Device) *Device {
	openMutex.Lock()
	defer openMutex.Unlock()
	openDevices[d] = struct{}{}
	return d
}

func untrack(d *Device) {
	openMutex.Lock()
	defer openMutex.Unlock()
	delete(openDevices, d)
}
