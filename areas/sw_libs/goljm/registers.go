//go:build darwin || linux || windows

package goljm

import "errors"

// DataType is the type of a Modbus register value (LJM_UINT16 and so on).
type DataType int32

// Data types.
const (
	Uint16  DataType = 0
	Uint32  DataType = 1
	Int32   DataType = 2
	Float32 DataType = 3
	// String is like Byte, but LJM adds a NUL terminator.
	String DataType = 98
	// Byte is raw bytes, with no byte-order conversion.
	Byte DataType = 99
)

// ReadName reads one register by name, such as "AIN0".
func (d *Device) ReadName(name string) (float64, error) {
	var value float64
	err := check(ljmEReadName(d.handle, name, &value))
	return value, err
}

// WriteName writes one register by name.
func (d *Device) WriteName(name string, value float64) error {
	return check(ljmEWriteName(d.handle, name, value))
}

// ReadAddress reads one register by Modbus address.
func (d *Device) ReadAddress(address int, dataType DataType) (float64, error) {
	var value float64
	err := check(ljmEReadAddress(d.handle, int32(address), int32(dataType), &value))
	return value, err
}

// WriteAddress writes one register by Modbus address.
func (d *Device) WriteAddress(address int, dataType DataType, value float64) error {
	return check(ljmEWriteAddress(d.handle, int32(address), int32(dataType), value))
}

// NameToAddress looks up a register name in LJM's constants. It doesn't talk to a device.
func NameToAddress(name string) (address int, dataType DataType, err error) {
	if err := Load(); err != nil {
		return 0, 0, err
	}
	var cAddress, cType int32
	if err := check(ljmNameToAddress(name, &cAddress, &cType)); err != nil {
		return 0, 0, err
	}
	return int(cAddress), DataType(cType), nil
}

// AddressToType looks up the data type of a Modbus address.
func AddressToType(address int) (DataType, error) {
	if err := Load(); err != nil {
		return 0, err
	}
	var dataType int32
	if err := check(ljmAddressToType(int32(address), &dataType)); err != nil {
		return 0, err
	}
	return DataType(dataType), nil
}

// AddressesToTypes looks up the data type of each address. If any address is unknown,
// it returns ErrInvalidAddress along with the types, where each unknown address has type -1.
func AddressesToTypes(addresses []int) ([]DataType, error) {
	if len(addresses) == 0 {
		return nil, errors.New("goljm: AddressesToTypes needs at least one address")
	}
	if err := Load(); err != nil {
		return nil, err
	}
	cAddresses := toInt32s(addresses)
	cTypes := make([]int32, len(addresses))
	err := check(ljmAddressesToTypes(int32(len(addresses)), &cAddresses[0], &cTypes[0]))
	types := make([]DataType, len(cTypes))
	for i, cType := range cTypes {
		types[i] = DataType(cType)
	}
	return types, err
}

// toInt32s converts Go ints to the C ints LJM takes.
func toInt32s(values []int) []int32 {
	converted := make([]int32, len(values))
	for i, value := range values {
		converted[i] = int32(value)
	}
	return converted
}
