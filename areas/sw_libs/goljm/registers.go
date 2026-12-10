//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"fmt"
	"math"
)

// DataType is the type of a Modbus register value (LJM_UINT16 and so on).
type DataType int32

// Data types.
const (
	TypeUint16  DataType = 0
	TypeUint32  DataType = 1
	TypeInt32   DataType = 2
	TypeFloat32 DataType = 3
	// TypeString is like TypeByte, but LJM adds a NUL terminator.
	TypeString DataType = 98
	// TypeByte is raw bytes, with no byte-order conversion.
	TypeByte DataType = 99
	// TypeInvalid marks an address that LJM doesn't know (LJM_INVALID_NAME_ADDRESS).
	TypeInvalid DataType = -1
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
	cAddress, err := toCAddress(address)
	if err != nil {
		return 0, err
	}
	var value float64
	err = check(ljmEReadAddress(d.handle, cAddress, int32(dataType), &value))
	return value, err
}

// WriteAddress writes one register by Modbus address.
func (d *Device) WriteAddress(address int, dataType DataType, value float64) error {
	cAddress, err := toCAddress(address)
	if err != nil {
		return err
	}
	return check(ljmEWriteAddress(d.handle, cAddress, int32(dataType), value))
}

// NameToAddress looks up a register name in LJM's constants. It doesn't talk to a device.
func NameToAddress(name string) (address int, dataType DataType, err error) {
	if err = Load(); err != nil {
		return 0, 0, err
	}
	var cAddress, cType int32
	err = check(ljmNameToAddress(name, &cAddress, &cType))
	if failed(err) {
		return 0, 0, err
	}
	return int(cAddress), DataType(cType), err
}

// AddressToType looks up the data type of a Modbus address.
func AddressToType(address int) (DataType, error) {
	cAddress, err := toCAddress(address)
	if err != nil {
		return 0, err
	}
	if err := Load(); err != nil {
		return 0, err
	}
	var dataType int32
	err = check(ljmAddressToType(cAddress, &dataType))
	if failed(err) {
		return 0, err
	}
	return DataType(dataType), err
}

// AddressesToTypes looks up the data type of each address. If any address is unknown,
// it returns ErrInvalidAddress along with the types, where each unknown address has TypeInvalid.
func AddressesToTypes(addresses []int) ([]DataType, error) {
	if len(addresses) == 0 {
		return nil, errors.New("goljm: AddressesToTypes needs at least one address")
	}
	cAddresses, err := toCAddresses(addresses)
	if err != nil {
		return nil, err
	}
	if err := Load(); err != nil {
		return nil, err
	}
	cTypes := make([]int32, len(addresses))
	err = check(ljmAddressesToTypes(int32(len(addresses)), &cAddresses[0], &cTypes[0]))
	types := make([]DataType, len(cTypes))
	for i, cType := range cTypes {
		types[i] = DataType(cType)
	}
	return types, err
}

// toCAddress converts a Modbus address for LJM. It rejects addresses outside Modbus's
// 16-bit range, which would otherwise wrap to a valid register when converted to a C int.
func toCAddress(address int) (int32, error) {
	if address < 0 || address > math.MaxUint16 {
		return 0, fmt.Errorf("goljm: address %d is outside 0 to 65535: %w", address, ErrInvalidAddress)
	}
	return int32(address), nil
}

func toCAddresses(addresses []int) ([]int32, error) {
	converted := make([]int32, len(addresses))
	for i, address := range addresses {
		var err error
		if converted[i], err = toCAddress(address); err != nil {
			return nil, err
		}
	}
	return converted, nil
}
