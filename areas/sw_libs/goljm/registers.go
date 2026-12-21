//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"fmt"
	"math"
)

// ReadName reads one register by name, such as "AIN0" (LJM_eReadName).
func (d *Device) ReadName(name string) (float64, error) {
	if err := checkNoNUL(name); err != nil {
		return 0, err
	}
	var value float64
	err := check(ljmEReadName(d.handle, name, &value))
	return value, err
}

// WriteName writes one register by name (LJM_eWriteName).
func (d *Device) WriteName(name string, value float64) error {
	if err := checkNoNUL(name); err != nil {
		return err
	}
	return check(ljmEWriteName(d.handle, name, value))
}

// ReadAddress reads one register by Modbus address (LJM_eReadAddress).
// An address outside 0 to 65535 returns [ErrInvalidAddress].
// The other methods that take addresses do the same.
func (d *Device) ReadAddress(address int, dataType DataType) (float64, error) {
	cAddress, err := toCAddress(address)
	if err != nil {
		return 0, err
	}
	var value float64
	err = check(ljmEReadAddress(d.handle, cAddress, int32(dataType), &value))
	return value, err
}

// WriteAddress writes one register by Modbus address (LJM_eWriteAddress).
func (d *Device) WriteAddress(address int, dataType DataType, value float64) error {
	cAddress, err := toCAddress(address)
	if err != nil {
		return err
	}
	return check(ljmEWriteAddress(d.handle, cAddress, int32(dataType), value))
}

// NameToAddress returns the address and type of a register name or alternate name
// (LJM_NameToAddress). It does not communicate with a device.
func NameToAddress(name string) (address int, dataType DataType, err error) {
	if err = checkNoNUL(name); err != nil {
		return 0, 0, err
	}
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

// AddressToType returns the data type of a Modbus address (LJM_AddressToType).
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

// AddressesToTypes returns the data type of each address (LJM_AddressesToTypes).
// It needs at least one address. An unknown address gets [TypeInvalid], and
// AddressesToTypes returns all the types with [ErrInvalidAddress].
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

// toCAddress rejects non-Modbus addresses, which could wrap to a valid one in a C int.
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
