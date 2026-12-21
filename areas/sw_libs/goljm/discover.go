//go:build darwin || linux || windows

package goljm

import (
	"fmt"
	"math"
	"net/netip"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/cabi"
)

// FoundDevice is a device that a scan found. To use it, open it with [Open].
type FoundDevice struct {
	DeviceType     DeviceType
	ConnectionType ConnectionType
	SerialNumber   int
	// IPAddress is the zero Addr if the connection is not TCP.
	IPAddress netip.Addr
	// Registers is set only by ListAllExtended.
	Registers []byte
}

// ListAll returns the devices that can be opened (LJM_ListAll). It does not open them.
// [DeviceAny] and [ConnectionAny] match all devices. It returns at most 128 devices.
func ListAll(deviceType DeviceType, connectionType ConnectionType) ([]FoundDevice, error) {
	if err := Load(); err != nil {
		return nil, err
	}
	list := newDeviceList(cabi.ListAllSize, 0)
	code := ljmListAll(int32(deviceType), int32(connectionType), &list.found,
		&list.deviceTypes[0], &list.connectionTypes[0], &list.serialNumbers[0], &list.ipAddresses[0])
	return foundDevices(list, code)
}

// ListAllS is [ListAll] with type names, such as "T7", "USB" or "ANY" (LJM_ListAllS).
func ListAllS(deviceType, connectionType string) ([]FoundDevice, error) {
	if err := checkNoNUL(deviceType, connectionType); err != nil {
		return nil, err
	}
	if err := Load(); err != nil {
		return nil, err
	}
	list := newDeviceList(cabi.ListAllSize, 0)
	code := ljmListAllS(deviceType, connectionType, &list.found,
		&list.deviceTypes[0], &list.connectionTypes[0], &list.serialNumbers[0], &list.ipAddresses[0])
	return foundDevices(list, code)
}

// RegisterQuery tells [ListAllExtended] to read Count registers that start at Address.
type RegisterQuery struct {
	Address int
	Count   int
}

// ListAllExtended is [ListAll] that also reads registers from each device (LJM_ListAllExtended).
// FoundDevice.Registers holds 2 bytes per register, in query order.
//
// It returns at most maxFound devices, and allocates buffers for that many.
// It needs at least one query, and maxFound of 1 or more.
// The queries can read at most 65536 registers per device in total.
func ListAllExtended(deviceType DeviceType, connectionType ConnectionType, queries []RegisterQuery, maxFound int) ([]FoundDevice, error) {
	if len(queries) == 0 || maxFound <= 0 || maxFound > math.MaxInt32 {
		return nil, fmt.Errorf("goljm: ListAllExtended needs at least one query and maxFound from 1 to %d", math.MaxInt32)
	}
	if err := Load(); err != nil {
		return nil, err
	}
	addresses := make([]int32, len(queries))
	counts := make([]int32, len(queries))
	registersPerDevice := 0
	for i, query := range queries {
		// LJM sizes its writes from these counts, so a bad one would overrun the buffer below.
		if query.Count <= 0 || query.Count > maxRegisterQuery || query.Address < 0 || query.Address > math.MaxUint16 {
			return nil, fmt.Errorf("goljm: ListAllExtended query %d: invalid %+v", i, query)
		}
		addresses[i], counts[i] = int32(query.Address), int32(query.Count)
		registersPerDevice += query.Count
		if registersPerDevice > maxRegisterQuery {
			return nil, fmt.Errorf("goljm: ListAllExtended queries read more than %d registers", maxRegisterQuery)
		}
	}
	bytesPerDevice := registersPerDevice * cabi.BytesPerRegister
	// The register buffer's size must not overflow, or LJM would write past a smaller buffer.
	if maxFound > math.MaxInt/bytesPerDevice {
		return nil, fmt.Errorf("goljm: ListAllExtended of %d devices reading %d bytes each is too large", maxFound, bytesPerDevice)
	}
	list := newDeviceList(maxFound, bytesPerDevice)
	code := ljmListAllExtended(int32(deviceType), int32(connectionType), int32(len(queries)), &addresses[0], &counts[0],
		int32(maxFound), &list.found, &list.deviceTypes[0], &list.connectionTypes[0], &list.serialNumbers[0], &list.ipAddresses[0],
		&list.registers[0])
	return foundDevices(list, code)
}

// maxRegisterQuery is the size of the Modbus address space. It also prevents buffer size overflow.
const maxRegisterQuery = math.MaxUint16 + 1

// deviceList holds the arrays that LJM_ListAll, LJM_ListAllS and LJM_ListAllExtended fill in.
// Pass LJM the address of found and of each slice's first element.
type deviceList struct {
	found                                                    int32
	deviceTypes, connectionTypes, serialNumbers, ipAddresses []int32
	// registers holds bytesPerDevice bytes per device, for LJM_ListAllExtended only.
	registers      []byte
	bytesPerDevice int
}

// newDeviceList returns a deviceList with room for size devices. A bytesPerDevice
// above 0 also makes room for that many register bytes per device.
func newDeviceList(size, bytesPerDevice int) *deviceList {
	list := &deviceList{
		deviceTypes:     make([]int32, size),
		connectionTypes: make([]int32, size),
		serialNumbers:   make([]int32, size),
		ipAddresses:     make([]int32, size),
	}
	if bytesPerDevice > 0 {
		list.registers = make([]byte, size*bytesPerDevice)
		list.bytesPerDevice = bytesPerDevice
	}
	return list
}

// devices returns the devices LJM found, in its order.
// It doesn't trust LJM's count past the arrays LJM filled.
func (l *deviceList) devices() []FoundDevice {
	devices := make([]FoundDevice, min(max(int(l.found), 0), len(l.deviceTypes)))
	for i := range devices {
		devices[i] = FoundDevice{
			DeviceType:     DeviceType(l.deviceTypes[i]),
			ConnectionType: ConnectionType(l.connectionTypes[i]),
			SerialNumber:   int(l.serialNumbers[i]),
			IPAddress:      cabi.IPv4(uint32(l.ipAddresses[i])),
		}
		if l.registers != nil {
			start, end := i*l.bytesPerDevice, (i+1)*l.bytesPerDevice
			devices[i].Registers = l.registers[start:end:end] // capped, so an append can't overwrite the next device
		}
	}
	return devices
}

// foundDevices returns devices on success or a warning, and nil on other errors.
func foundDevices(list *deviceList, code int32) ([]FoundDevice, error) {
	err := check(code)
	if failed(err) {
		return nil, err
	}
	return list.devices(), err
}

// SpecificIPsInfo returns a JSON report on how LJM parsed the specific IPs file,
// LJM_SPECIFIC_IPS_FILE (LJM_GetSpecificIPsInfo). The report has the keys
// errorCode, IPs, message, filePath and invalidIPs.
//
// If the file has an error, such as [ErrConfigParsingError], SpecificIPsInfo returns
// both the report and the error.
func SpecificIPsInfo() (string, error) {
	return readInfo(ljmGetSpecificIPsInfo)
}

// DeepSearchInfo is [SpecificIPsInfo] for the deep search file,
// LJM_DEEP_SEARCH_FILE (LJM_GetDeepSearchInfo).
func DeepSearchInfo() (string, error) {
	return readInfo(ljmGetDeepSearchInfo)
}

// readInfo copies the string LJM allocated, then frees it with LJM_CleanInfo.
func readInfo(get func(infoHandle *int32, info **byte) int32) (string, error) {
	if err := Load(); err != nil {
		return "", err
	}
	var infoHandle int32
	var info *byte // points to memory LJM owns until CleanInfo
	err := check(get(&infoHandle, &info))
	report := cabi.CString(info)
	// The handle owns the memory, not info, so clean it even when LJM left info nil.
	if cleanErr := check(ljmCleanInfo(infoHandle)); err == nil {
		err = cleanErr
	}
	return report, err
}
