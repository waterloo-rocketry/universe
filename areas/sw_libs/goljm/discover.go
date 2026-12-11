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

// FoundDevice is a device that ListAll found. It may be opened with Open.
type FoundDevice struct {
	DeviceType     DeviceType
	ConnectionType ConnectionType
	SerialNumber   int
	// IPAddress is the zero netip.Addr unless the connection uses TCP.
	IPAddress netip.Addr
	// Registers holds the bytes ListAllExtended read, in query order. ListAll leaves it nil.
	Registers []byte
}

// ListAll scans for devices of a type on a connection. DeviceAny and ConnectionAny match everything.
// It only reports devices; open one with Open.
func ListAll(deviceType DeviceType, connectionType ConnectionType) ([]FoundDevice, error) {
	if err := Load(); err != nil {
		return nil, err
	}
	list := devicelist.New(cabi.ListAllSize, 0)
	code := ljmListAll(int32(deviceType), int32(connectionType), &list.Found,
		&list.DeviceTypes[0], &list.ConnectionTypes[0], &list.SerialNumbers[0], &list.IPAddresses[0])
	return foundDevices(list, code)
}

// ListAllS is ListAll with type names, such as "T7" and "USB", or "ANY".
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

// RegisterQuery asks ListAllExtended to read Count registers starting at Address.
type RegisterQuery struct {
	Address int
	Count   int
}

// ListAllExtended is ListAll that also reads registers from each device it finds,
// returning at most maxFound devices. As in LJM, maxFound sizes the result buffers,
// so a large one allocates memory for that many devices even if fewer are found.
// The queries may read up to 65536 registers from each device in all.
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

// maxRegisterQuery caps the registers that the queries read from one device, so the buffer size can't overflow.
// No Modbus register range is larger than the 65536-register address space.
const maxRegisterQuery = math.MaxUint16 + 1

// foundDevices converts what LJM found. It returns devices alongside a warning, and none with other errors.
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

// SpecificIPsInfo returns LJM's JSON report on parsing its specific IPs file (LJM_SPECIFIC_IPS_FILE).
// On a parse error it returns the report and the error together, because the report says what failed.
func SpecificIPsInfo() (string, error) {
	return readInfo(ljmGetSpecificIPsInfo)
}

// DeepSearchInfo returns LJM's JSON report on parsing its deep search file (LJM_DEEP_SEARCH_FILE).
// On a parse error it returns the report and the error together.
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
	if info != nil {
		if cleanErr := check(ljmCleanInfo(infoHandle)); err == nil {
			err = cleanErr
		}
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
