//go:build darwin || linux || windows

package goljm

import (
	"fmt"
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
		return nil, fmt.Errorf("goljm: ListAllExtended needs at least one query and maxFound > 0")
	}
	if err := Load(); err != nil {
		return nil, err
	}
	addresses := make([]int32, len(queries))
	counts := make([]int32, len(queries))
	registersPerDevice := 0
	for i, query := range queries {
		addresses[i], counts[i] = int32(query.Address), int32(query.Count)
		registersPerDevice += query.Count
	}
	bytesPerDevice := registersPerDevice * bytesPerRegister
	var list deviceList
	list.allocate(maxFound)
	registers := make([]byte, max(maxFound*bytesPerDevice, 1)) // &registers[0] needs one byte even for empty reads
	code := ljmListAllExtended(int32(deviceType), int32(connectionType), int32(len(queries)), &addresses[0], &counts[0],
		int32(maxFound), &list.found, &list.deviceTypes[0], &list.connectionTypes[0], &list.serialNumbers[0], &list.ipAddresses[0],
		&registers[0])
	devices, err := list.devices(code)
	for i := range devices {
		devices[i].Registers = registers[i*bytesPerDevice : (i+1)*bytesPerDevice]
	}
	return devices, err
}

// deviceList holds the arrays that LJM's list functions fill in.
type deviceList struct {
	found                                                    int32
	deviceTypes, connectionTypes, serialNumbers, ipAddresses []int32
}

func (l *deviceList) allocate(size int) {
	l.deviceTypes = make([]int32, size)
	l.connectionTypes = make([]int32, size)
	l.serialNumbers = make([]int32, size)
	l.ipAddresses = make([]int32, size)
}

func (l *deviceList) devices(code int32) ([]FoundDevice, error) {
	if err := check(code); err != nil {
		return nil, err
	}
	devices := make([]FoundDevice, l.found)
	for i := range devices {
		devices[i] = FoundDevice{
			DeviceType:     DeviceType(l.deviceTypes[i]),
			ConnectionType: ConnectionType(l.connectionTypes[i]),
			SerialNumber:   int(l.serialNumbers[i]),
			IPAddress:      ipFromNumber(uint32(l.ipAddresses[i])),
		}
	}
	return devices, nil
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
