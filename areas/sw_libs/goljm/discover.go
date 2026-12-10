//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"fmt"
	"math"
	"net/netip"
	"unsafe"
)

// listAllSize is LJM_LIST_ALL_SIZE, the most devices ListAll and ListAllS return.
const listAllSize = 128

// bytesPerRegister is LJM_BYTES_PER_REGISTER.
const bytesPerRegister = 2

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
	var list deviceList
	list.allocate(listAllSize)
	code := ljmListAll(int32(deviceType), int32(connectionType), &list.found,
		&list.deviceTypes[0], &list.connectionTypes[0], &list.serialNumbers[0], &list.ipAddresses[0])
	return list.devices(code)
}

// ListAllS is ListAll with type names, such as "T7" and "USB", or "ANY".
func ListAllS(deviceType, connectionType string) ([]FoundDevice, error) {
	if err := Load(); err != nil {
		return nil, err
	}
	var list deviceList
	list.allocate(listAllSize)
	code := ljmListAllS(deviceType, connectionType, &list.found,
		&list.deviceTypes[0], &list.connectionTypes[0], &list.serialNumbers[0], &list.ipAddresses[0])
	return list.devices(code)
}

// RegisterQuery asks ListAllExtended to read Count registers starting at Address.
type RegisterQuery struct {
	Address int
	Count   int
}

// ListAllExtended is ListAll that also reads registers from each device it finds,
// returning at most maxFound devices.
func ListAllExtended(deviceType DeviceType, connectionType ConnectionType, queries []RegisterQuery, maxFound int) ([]FoundDevice, error) {
	if len(queries) == 0 || maxFound <= 0 {
		return nil, errors.New("goljm: ListAllExtended needs at least one query and maxFound > 0")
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
	}
	var list deviceList
	list.allocate(maxFound)
	list.bytesPerDevice = registersPerDevice * bytesPerRegister
	list.registers = make([]byte, maxFound*list.bytesPerDevice)
	code := ljmListAllExtended(int32(deviceType), int32(connectionType), int32(len(queries)), &addresses[0], &counts[0],
		int32(maxFound), &list.found, &list.deviceTypes[0], &list.connectionTypes[0], &list.serialNumbers[0], &list.ipAddresses[0],
		&list.registers[0])
	return list.devices(code)
}

// maxRegisterQuery caps one RegisterQuery, so the buffer size can't overflow.
// No Modbus register range is larger than the 65536-register address space.
const maxRegisterQuery = math.MaxUint16 + 1

// deviceList holds the arrays that LJM's list functions fill in.
type deviceList struct {
	found                                                    int32
	deviceTypes, connectionTypes, serialNumbers, ipAddresses []int32
	// registers holds bytesPerDevice bytes per device, for ListAllExtended only.
	registers      []byte
	bytesPerDevice int
}

func (l *deviceList) allocate(size int) {
	l.deviceTypes = make([]int32, size)
	l.connectionTypes = make([]int32, size)
	l.serialNumbers = make([]int32, size)
	l.ipAddresses = make([]int32, size)
}

// devices converts what LJM found. It returns devices alongside a warning, and none with other errors.
func (l *deviceList) devices(code int32) ([]FoundDevice, error) {
	err := check(code)
	var ljmError Error
	if err != nil && !(errors.As(err, &ljmError) && ljmError.IsWarning()) {
		return nil, err
	}
	// Don't trust LJM's count past the arrays it filled.
	devices := make([]FoundDevice, min(max(int(l.found), 0), len(l.deviceTypes)))
	for i := range devices {
		devices[i] = FoundDevice{
			DeviceType:     DeviceType(l.deviceTypes[i]),
			ConnectionType: ConnectionType(l.connectionTypes[i]),
			SerialNumber:   int(l.serialNumbers[i]),
			IPAddress:      ipFromNumber(uint32(l.ipAddresses[i])),
		}
		if l.registers != nil {
			start, end := i*l.bytesPerDevice, (i+1)*l.bytesPerDevice
			devices[i].Registers = l.registers[start:end:end] // capped, so an append can't overwrite the next device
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
