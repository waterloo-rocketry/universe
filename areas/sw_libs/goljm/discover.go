//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"fmt"
	"math"
	"net/netip"
	"unsafe"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/cabi"
	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/devicelist"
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
	list := devicelist.New(cabi.ListAllSize, 0)
	code := ljmListAll(int32(deviceType), int32(connectionType), &list.Found,
		&list.DeviceTypes[0], &list.ConnectionTypes[0], &list.SerialNumbers[0], &list.IPAddresses[0])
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
	list := devicelist.New(cabi.ListAllSize, 0)
	code := ljmListAllS(deviceType, connectionType, &list.Found,
		&list.DeviceTypes[0], &list.ConnectionTypes[0], &list.SerialNumbers[0], &list.IPAddresses[0])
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
	list := devicelist.New(maxFound, bytesPerDevice)
	code := ljmListAllExtended(int32(deviceType), int32(connectionType), int32(len(queries)), &addresses[0], &counts[0],
		int32(maxFound), &list.Found, &list.DeviceTypes[0], &list.ConnectionTypes[0], &list.SerialNumbers[0], &list.IPAddresses[0],
		&list.Registers[0])
	return foundDevices(list, code)
}

// maxRegisterQuery is the size of the Modbus address space. It also prevents buffer size overflow.
const maxRegisterQuery = math.MaxUint16 + 1

// foundDevices returns devices on success or a warning, and nil on other errors.
func foundDevices(list *devicelist.List, code int32) ([]FoundDevice, error) {
	err := check(code)
	var ljmError Error
	if err != nil && !(errors.As(err, &ljmError) && ljmError.IsWarning()) {
		return nil, err
	}
	found := list.Devices()
	devices := make([]FoundDevice, len(found))
	for i, device := range found {
		devices[i] = FoundDevice{
			DeviceType:     DeviceType(device.DeviceType),
			ConnectionType: ConnectionType(device.ConnectionType),
			SerialNumber:   int(device.SerialNumber),
			IPAddress:      device.IPAddress,
			Registers:      device.Registers,
		}
	}
	return devices, err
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
	report := copyCString(info)
	// The handle owns the memory, not info, so clean it even when LJM left info nil.
	if cleanErr := check(ljmCleanInfo(infoHandle)); err == nil {
		err = cleanErr
	}
	return report, err
}

// copyCString copies a NUL-terminated string from memory that Go doesn't own.
func copyCString(text *byte) string {
	if text == nil {
		return ""
	}
	length := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(text), length)) != 0 {
		length++
	}
	return string(unsafe.Slice(text, length))
}
