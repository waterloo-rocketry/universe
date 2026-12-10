// Package devicelist holds the arrays that LJM's list functions fill in,
// and reads the devices out of them.
package devicelist

import (
	"net/netip"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/cabi"
)

// List holds the arrays that LJM_ListAll, LJM_ListAllS and LJM_ListAllExtended fill in.
// Pass LJM the address of Found and of each slice's first element.
type List struct {
	Found                                                    int32
	DeviceTypes, ConnectionTypes, SerialNumbers, IPAddresses []int32
	// Registers holds BytesPerDevice bytes per device, for LJM_ListAllExtended only.
	Registers      []byte
	BytesPerDevice int
}

// New returns a List with room for size devices. A bytesPerDevice above 0 also
// makes room for that many register bytes per device.
func New(size, bytesPerDevice int) *List {
	list := &List{
		DeviceTypes:     make([]int32, size),
		ConnectionTypes: make([]int32, size),
		SerialNumbers:   make([]int32, size),
		IPAddresses:     make([]int32, size),
	}
	if bytesPerDevice > 0 {
		list.Registers = make([]byte, size*bytesPerDevice)
		list.BytesPerDevice = bytesPerDevice
	}
	return list
}

// Device is a device that LJM found, with LJM's numbers for its types.
type Device struct {
	DeviceType, ConnectionType, SerialNumber int32
	// IPAddress is the zero netip.Addr if LJM gave none.
	IPAddress netip.Addr
	// Registers is nil unless the List has register bytes.
	Registers []byte
}

// Devices returns the devices LJM found, in its order.
// It doesn't trust LJM's count past the arrays LJM filled.
func (l *List) Devices() []Device {
	devices := make([]Device, min(max(int(l.Found), 0), len(l.DeviceTypes)))
	for i := range devices {
		devices[i] = Device{
			DeviceType:     l.DeviceTypes[i],
			ConnectionType: l.ConnectionTypes[i],
			SerialNumber:   l.SerialNumbers[i],
			IPAddress:      cabi.IPv4(uint32(l.IPAddresses[i])),
		}
		if l.Registers != nil {
			start, end := i*l.BytesPerDevice, (i+1)*l.BytesPerDevice
			devices[i].Registers = l.Registers[start:end:end] // capped, so an append can't overwrite the next device
		}
	}
	return devices
}
